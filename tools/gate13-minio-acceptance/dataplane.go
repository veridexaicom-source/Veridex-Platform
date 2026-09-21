package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"

	"github.com/minio/minio-go/v7"
)

// objectFixture is one object the checks wrote, remembered so G13-C6 can
// prove afterwards that it is still present and still byte-identical.
type objectFixture struct {
	key    string
	size   int64
	sha256 string
}

// written is the corpus the data-plane checks build and the resilience checks
// verify. It is package-level because the plan's acceptance evidence is a
// sequence, not a set: "checksum and object count match" is a claim about the
// objects the earlier clauses wrote, including the ones written while an
// instance was down.
var written []objectFixture

// inDoubtWrites counts PUTs that returned an error to the client during a
// deliberate failure injection. Such a write has an AMBIGUOUS outcome: the
// object may have been committed server-side before the response was lost.
// G13-C6 must allow for that, because an object store is not required to
// roll back a write whose acknowledgement the client never received -- and
// on a hard kill at grace period 0, that is precisely what happens to the
// request in flight.
var inDoubtWrites int

// checkWriteReadDelete is G13-C2, the plan's "write/read/delete".
func checkWriteReadDelete(ctx context.Context, r *runner) result {
	res := result{Command: r.targetIdentity}

	if err := r.ensureBucket(ctx); err != nil {
		return res.fail("%v", err)
	}
	res.logf("bucket %s ready", r.cfg.bucket)

	// A round trip that verifies content, not just that the calls returned.
	// An object store that returns 200 and different bytes passes a
	// call-level test and fails this one.
	key := r.key("g13-c2/roundtrip")
	payload := make([]byte, 1<<20)
	if _, err := rand.Read(payload); err != nil {
		return res.fail("generate payload: %v", err)
	}
	sum := sha256.Sum256(payload)
	want := hex.EncodeToString(sum[:])

	if _, err := r.s3.PutObject(ctx, r.cfg.bucket, key, bytes.NewReader(payload), int64(len(payload)),
		minio.PutObjectOptions{ContentType: "application/octet-stream"}); err != nil {
		return res.fail("put %s: %v", key, err)
	}
	res.logf("wrote %s (%d bytes, sha256 %s)", key, len(payload), want)

	obj, err := r.s3.GetObject(ctx, r.cfg.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return res.fail("get %s: %v", key, err)
	}
	got, err := io.ReadAll(obj)
	_ = obj.Close()
	if err != nil {
		return res.fail("read %s: %v", key, err)
	}
	gotSum := sha256.Sum256(got)
	gotHex := hex.EncodeToString(gotSum[:])
	if gotHex != want {
		return res.fail("read back %d bytes with sha256 %s, wrote %d bytes with sha256 %s", len(got), gotHex, len(payload), want)
	}
	res.logf("read back %d bytes, sha256 matches", len(got))

	if err := r.s3.RemoveObject(ctx, r.cfg.bucket, key, minio.RemoveObjectOptions{}); err != nil {
		return res.fail("delete %s: %v", key, err)
	}
	// A delete that does not delete is the failure worth catching here.
	if _, err := r.s3.StatObject(ctx, r.cfg.bucket, key, minio.StatObjectOptions{}); err == nil {
		return res.fail("object %s still exists after delete", key)
	} else if minio.ToErrorResponse(err).Code != "NoSuchKey" {
		return res.fail("stat after delete returned an unexpected error: %v", err)
	}
	res.logf("deleted %s; stat now reports NoSuchKey", key)

	return res.pass()
}

// checkMultipart is G13-C3, the plan's "multipart test".
//
// Multipart is called out separately because it exercises a different path:
// parts are written and then assembled, and on a distributed set the parts of
// one object are spread across the erasure set. An object store can round
// trip a 1 MiB PUT and still corrupt a composed upload.
func checkMultipart(ctx context.Context, r *runner) result {
	res := result{Command: r.targetIdentity}

	if err := r.ensureBucket(ctx); err != nil {
		return res.fail("%v", err)
	}

	size := r.cfg.multipartSize
	key := r.key("g13-c3/multipart")

	// Hash while streaming rather than holding the object in memory twice.
	hasher := sha256.New()
	src := io.TeeReader(io.LimitReader(rand.Reader, size), hasher)

	// PartSize 16 MiB is the minimum MinIO accepts; with the default 48 MiB
	// object that is three parts, so the upload really is composed.
	info, err := r.s3.PutObject(ctx, r.cfg.bucket, key, src, size, minio.PutObjectOptions{
		PartSize:    16 << 20,
		ContentType: "application/octet-stream",
	})
	if err != nil {
		return res.fail("multipart put %s: %v", key, err)
	}
	want := hex.EncodeToString(hasher.Sum(nil))
	parts := (size + (16 << 20) - 1) / (16 << 20)
	res.logf("uploaded %s: %d bytes in %d parts, etag %s", key, info.Size, parts, info.ETag)

	// A composed ETag carries a "-N" suffix naming the part count. Its
	// absence means the SDK sent one PUT and the check did not test
	// multipart at all.
	if !bytes.Contains([]byte(info.ETag), []byte("-")) {
		return res.fail("etag %s has no part-count suffix: the upload was not multipart, so this check proved nothing", info.ETag)
	}

	obj, err := r.s3.GetObject(ctx, r.cfg.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return res.fail("get %s: %v", key, err)
	}
	readHasher := sha256.New()
	n, err := io.Copy(readHasher, obj)
	_ = obj.Close()
	if err != nil {
		return res.fail("read %s: %v", key, err)
	}
	got := hex.EncodeToString(readHasher.Sum(nil))
	if n != size || got != want {
		return res.fail("read back %d bytes sha256 %s, uploaded %d bytes sha256 %s", n, got, size, want)
	}
	res.logf("read back %d bytes, sha256 matches across %d parts", n, parts)

	written = append(written, objectFixture{key: key, size: size, sha256: want})
	return res.pass()
}

// putVerified writes one object and records it for the G13-C6 corpus.
func putVerified(ctx context.Context, r *runner, key string, size int64) (objectFixture, error) {
	payload := make([]byte, size)
	if _, err := rand.Read(payload); err != nil {
		return objectFixture{}, fmt.Errorf("generate payload: %w", err)
	}
	sum := sha256.Sum256(payload)
	f := objectFixture{key: key, size: size, sha256: hex.EncodeToString(sum[:])}
	if _, err := r.s3.PutObject(ctx, r.cfg.bucket, key, bytes.NewReader(payload), size,
		minio.PutObjectOptions{ContentType: "application/octet-stream"}); err != nil {
		return objectFixture{}, fmt.Errorf("put %s: %w", key, err)
	}
	return f, nil
}

// verifyObject reads one object back and compares its digest.
func verifyObject(ctx context.Context, r *runner, f objectFixture) error {
	obj, err := r.s3.GetObject(ctx, r.cfg.bucket, f.key, minio.GetObjectOptions{})
	if err != nil {
		return fmt.Errorf("get %s: %w", f.key, err)
	}
	hasher := sha256.New()
	n, err := io.Copy(hasher, obj)
	_ = obj.Close()
	if err != nil {
		return fmt.Errorf("read %s: %w", f.key, err)
	}
	if n != f.size {
		return fmt.Errorf("%s: read %d bytes, wrote %d", f.key, n, f.size)
	}
	if got := hex.EncodeToString(hasher.Sum(nil)); got != f.sha256 {
		return fmt.Errorf("%s: sha256 %s, wrote %s", f.key, got, f.sha256)
	}
	return nil
}
