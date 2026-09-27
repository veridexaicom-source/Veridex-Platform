package main

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/minio/minio-go/v7"
)

// Gate 22 steps 2 and 6 ("Identify encrypted data dependent on it", "Verify
// old objects remain readable") were first answered by absence: MinIO's KMS
// had never been configured here, so no object could depend on the disclosed
// key. That is an inference from configuration. These two checks replace it
// with an observation: every stored object version is asked for its own
// encryption header.
//
// Both are read-only. Neither calls ensureBucket, writes, or deletes, so
// they are safe to aim at every bucket on the server, not just the
// acceptance bucket.

// objectClass is what an object's own headers say about the key protecting it.
type objectClass int

const (
	classPlaintext   objectClass = iota // no SSE header: depends on no key
	classReplacement                    // aws:kms under exactly veridex-object-key-1
	classOther                          // any other key, or a key that cannot be identified
)

// sseOf reads the encryption type and KMS key id the server reports.
// minio-go canonicalises header names into Metadata; both spellings are
// tried so a library change cannot turn "encrypted" into "not encrypted".
func sseOf(info minio.ObjectInfo) (typ, keyID string) {
	for _, h := range []string{"X-Amz-Server-Side-Encryption", "x-amz-server-side-encryption"} {
		if v := info.Metadata.Get(h); v != "" {
			typ = v
			break
		}
	}
	for _, h := range []string{
		"X-Amz-Server-Side-Encryption-Aws-Kms-Key-Id",
		"x-amz-server-side-encryption-aws-kms-key-id",
	} {
		if v := info.Metadata.Get(h); v != "" {
			keyID = v
			break
		}
	}
	return typ, keyID
}

// classify is deliberately strict. Only two outcomes prove an object does
// not depend on the disclosed key: no encryption at all, or aws:kms naming
// the replacement exactly. AES256 (SSE-S3) is classOther because with a KMS
// configured MinIO seals SSE-S3 objects under its default key without
// naming it, so the header alone cannot rule out the old key. aws:kms with
// no key id is classOther for the same reason.
func classify(typ, keyID string) objectClass {
	switch {
	case typ == "":
		return classPlaintext
	case strings.EqualFold(typ, "aws:kms") && kmsKeyIDIsReplacement(keyID):
		return classReplacement
	default:
		return classOther
	}
}

// unreadablePrefix marks a version whose headers could not be read at all.
// It fails closed like any other unproven key, but the evidence says "could
// not verify" rather than implying the object was seen under a wrong key: a
// delete between listing and stat, or a transient error, lands here too.
const unreadablePrefix = "UNREADABLE: "

// storedVersion is one object version as listed and stat'ed.
type storedVersion struct {
	bucket, key, versionID string
	size                   int64
	etag                   string
	typ, keyID             string
}

func (v storedVersion) String() string {
	id := v.bucket + "/" + v.key
	if v.versionID != "" {
		id += " (version " + v.versionID + ")"
	}
	return id
}

// inventory lists every non-delete-marker version in every bucket and stats
// each one. It returns an error only when the listing itself cannot be
// completed, because a partial inventory would let an unlisted object hide.
func inventory(ctx context.Context, r *runner) ([]storedVersion, []string, error) {
	buckets, err := r.s3.ListBuckets(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("list buckets: %w", err)
	}
	sort.Slice(buckets, func(i, j int) bool { return buckets[i].Name < buckets[j].Name })

	var out []storedVersion
	var names []string
	for _, b := range buckets {
		names = append(names, b.Name)
		for obj := range r.s3.ListObjects(ctx, b.Name, minio.ListObjectsOptions{Recursive: true, WithVersions: true}) {
			if obj.Err != nil {
				return nil, nil, fmt.Errorf("list %s: %w", b.Name, obj.Err)
			}
			if obj.IsDeleteMarker {
				continue
			}
			// The listed version id is sent back unchanged, including a
			// literal "null". Omitting it would stat the key's CURRENT
			// version instead, so a "null" version under another key,
			// with a newer version on top, would be judged by the newer
			// version's headers.
			info, err := r.s3.StatObject(ctx, b.Name, obj.Key, minio.StatObjectOptions{VersionID: obj.VersionID})
			if err != nil {
				// An SSE-C object cannot be stat'ed without its customer
				// key. That is a key this check cannot rule out, so it
				// becomes classOther rather than being skipped.
				out = append(out, storedVersion{bucket: b.Name, key: obj.Key, versionID: obj.VersionID,
					size: obj.Size, typ: unreadablePrefix + err.Error()})
				continue
			}
			typ, id := sseOf(info)
			out = append(out, storedVersion{bucket: b.Name, key: obj.Key, versionID: obj.VersionID,
				size: info.Size, etag: info.ETag, typ: typ, keyID: id})
		}
	}
	return out, names, nil
}

// checkKeyInventory is G22-C2: "Identify encrypted data dependent on it."
func checkKeyInventory(ctx context.Context, r *runner) result {
	res := result{Command: r.targetIdentity}

	all, buckets, err := inventory(ctx, r)
	if err != nil {
		return res.fail("%v", err)
	}
	res.logf("buckets on the server (%d): %s", len(buckets), strings.Join(buckets, ", "))

	perBucket := map[string][3]int{}
	var other []storedVersion
	for _, v := range all {
		c := classify(v.typ, v.keyID)
		n := perBucket[v.bucket]
		n[c]++
		perBucket[v.bucket] = n
		if c == classOther {
			other = append(other, v)
		}
	}
	for _, b := range buckets {
		n := perBucket[b]
		res.logf("  %s: %d plaintext, %d under %s, %d other", b, n[classPlaintext], n[classReplacement], expectedKMSKeyName, n[classOther])
	}
	res.logf("object versions inventoried: %d", len(all))
	// Says whether the live run exercised the "null" version path at all,
	// or only the unit test did.
	nulls := 0
	for _, v := range all {
		if v.versionID == "null" {
			nulls++
		}
	}
	res.logf("of which listed with version id \"null\": %d", nulls)

	if len(other) > 0 {
		for _, v := range other {
			if strings.HasPrefix(v.typ, unreadablePrefix) {
				res.logf("  COULD NOT VERIFY: %s — %s", v, strings.TrimPrefix(v.typ, unreadablePrefix))
				continue
			}
			res.logf("  NOT PROVABLY FREE OF THE DISCLOSED KEY: %s — encryption %q, key id %q", v, v.typ, v.keyID)
		}
		return res.fail("%d object version(s) are encrypted under a key other than %s, or under a key the server does not name", len(other), expectedKMSKeyName)
	}
	res.logf("no object version depends on any key other than %s: none depends on the disclosed key", expectedKMSKeyName)
	res.Limitations = "Covers every bucket and every object version the root identity can list at the moment of the run; objects written after it are not covered. It relies on MinIO's own encryption headers, which name a key but do not fingerprint its material."
	return res.pass()
}

// checkOldObjectsReadable is G22-C6: "Verify old objects remain readable."
//
// The objects the plan means are those sealed under the old key; G22-C2
// proves there are none. The objects that do predate the key change are the
// plaintext ones, and the risk the step guards against still applies to
// them: turning on MINIO_KMS_AUTO_ENCRYPTION must not make existing data
// unreadable. So each is read in full, and a single-part object's content is
// checked against its ETag, which for an unencrypted single-part upload is
// the MD5 of the content.
func checkOldObjectsReadable(ctx context.Context, r *runner) result {
	res := result{Command: r.targetIdentity}

	all, _, err := inventory(ctx, r)
	if err != nil {
		return res.fail("%v", err)
	}

	var plain []storedVersion
	var other int
	for _, v := range all {
		switch classify(v.typ, v.keyID) {
		case classPlaintext:
			plain = append(plain, v)
		case classOther:
			other++
		}
	}
	if other > 0 {
		return res.fail("%d object version(s) are under a key other than %s; G22-C2 must pass first, and those are the objects this step is really about", other, expectedKMSKeyName)
	}
	res.logf("object versions under the old key: 0 (see G22-C2)")
	if len(plain) == 0 {
		res.logf("no plaintext object version exists either: nothing predates the key change")
		res.Limitations = "Vacuous: no object on the server predates the key change, so there is no old object whose readability could be shown."
		return res.pass()
	}

	var md5Checked, sizeOnly int64
	var bytesRead int64
	for _, v := range plain {
		obj, err := r.s3.GetObject(ctx, v.bucket, v.key, minio.GetObjectOptions{VersionID: v.versionID})
		if err != nil {
			return res.fail("get %s: %v", v, err)
		}
		h := md5.New()
		n, err := io.Copy(h, obj)
		_ = obj.Close()
		if err != nil {
			return res.fail("read %s: %v", v, err)
		}
		if n != v.size {
			return res.fail("read %d bytes of %s, server reports %d", n, v, v.size)
		}
		bytesRead += n
		// For an unencrypted single-part upload the ETag is the content
		// MD5, unless MinIO compression is on (no MINIO_COMPRESS* env is
		// set; admin-config compression is not checked). A mismatch from
		// that cause fails closed, never passes.
		if singlePartETag(v.etag) {
			if got := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(got, v.etag) {
				return res.fail("%s content md5 %s does not match its ETag %s", v, got, v.etag)
			}
			md5Checked++
		} else {
			sizeOnly++
		}
	}
	res.logf("pre-activation plaintext object versions read in full: %d (%d bytes)", len(plain), bytesRead)
	res.logf("  content matched ETag md5: %d; multipart, length checked only: %d", md5Checked, sizeOnly)
	res.Limitations = fmt.Sprintf("No object on this platform was ever sealed under the disclosed key (G22-C2), so the plan's case of an old-key object is empty and is not exercised. What is shown is that the %d object versions that predate activation all read back in full after it. Multipart objects (%d) are checked for length only: their ETag is not a content hash.", len(plain), sizeOnly)
	return res.pass()
}

// singlePartETag reports whether an ETag is a plain MD5 (32 hex characters,
// no "-N" part count).
func singlePartETag(etag string) bool {
	if len(etag) != 32 {
		return false
	}
	_, err := hex.DecodeString(etag)
	return err == nil
}
