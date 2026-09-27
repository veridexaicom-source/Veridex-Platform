package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"strings"

	"github.com/minio/minio-go/v7"
)

// expectedKMSKeyName is the name half of MINIO_KMS_SECRET_KEY
// (<name>:<base64>), as committed in minio-kms-key.enc.yaml. The name is not
// secret; only the key material is.
const expectedKMSKeyName = "veridex-object-key-1"

// kmsKeyIDIsReplacement matches the key id MinIO reports against the
// replacement exactly. A substring test would accept "veridex-object-key-10"
// or "not-veridex-object-key-1" as the replacement.
func kmsKeyIDIsReplacement(id string) bool {
	return id == expectedKMSKeyName || id == "arn:aws:kms:"+expectedKMSKeyName
}

// checkServerSideEncryption is G22-C7, the last incomplete step of Gate 22:
// "Verify new objects use the replacement key."
//
// It proves the thing the gate is actually about. Gate 22 replaced a KMS key
// that had been committed in plaintext to a manifest; a replacement that is
// configured but not actually applied to writes would close the incident on
// paper while leaving objects unencrypted.
//
// The check is deliberately not "did MinIO start with a KMS key set" — that
// is configuration, and configuration is what failed in the original
// incident, where an override sat silently invalid for months while everyone
// believed it was in force. This writes an object through the S3 API and
// reads the server's own encryption header back.
//
// MINIO_KMS_AUTO_ENCRYPTION=on means the client does NOT request encryption.
// The request below asks for nothing; the server encrypting it anyway is the
// evidence. A check that passed SSE options in would prove only that MinIO
// honours an explicit request, which is a weaker claim.
func checkServerSideEncryption(ctx context.Context, r *runner) result {
	res := result{Command: r.targetIdentity}

	if err := r.ensureBucket(ctx); err != nil {
		return res.fail("%v", err)
	}

	key := r.key("g22-c7/auto-encrypted")
	payload := make([]byte, 512<<10)
	if _, err := rand.Read(payload); err != nil {
		return res.fail("generate payload: %v", err)
	}
	sum := sha256.Sum256(payload)
	want := hex.EncodeToString(sum[:])

	// No SSE options: auto-encryption must apply on its own.
	if _, err := r.s3.PutObject(ctx, r.cfg.bucket, key, bytes.NewReader(payload), int64(len(payload)),
		minio.PutObjectOptions{ContentType: "application/octet-stream"}); err != nil {
		return res.fail("put %s: %v", key, err)
	}
	res.logf("wrote %s (%d bytes) with NO encryption requested by the client", key, len(payload))

	info, err := r.s3.StatObject(ctx, r.cfg.bucket, key, minio.StatObjectOptions{})
	if err != nil {
		return res.fail("stat %s: %v", key, err)
	}

	// minio-go lowercases and canonicalises header names into Metadata.
	sse := ""
	for _, h := range []string{"X-Amz-Server-Side-Encryption", "x-amz-server-side-encryption"} {
		if v := info.Metadata.Get(h); v != "" {
			sse = v
			break
		}
	}
	if sse == "" {
		return res.fail("object %s came back with no x-amz-server-side-encryption header: auto-encryption is NOT in force, so Gate 22's replacement key is configured but not protecting writes", key)
	}
	res.logf("server reports x-amz-server-side-encryption: %s", sse)

	// MinIO reports aws:kms once MINIO_KMS_SECRET_KEY is configured, and
	// AES256 only when encrypting without a KMS. An earlier version of this
	// check asserted AES256 and failed a correctly-encrypted object: the
	// server said aws:kms because the replacement key IS a KMS key. The
	// expectation was wrong, not the system.
	//
	// aws:kms is the stronger outcome, because it carries a key id — which
	// is what lets this check prove the plan's actual wording, "new objects
	// use the REPLACEMENT key", rather than merely that they are encrypted.
	switch {
	case strings.EqualFold(sse, "aws:kms"):
		id := ""
		for _, h := range []string{
			"X-Amz-Server-Side-Encryption-Aws-Kms-Key-Id",
			"x-amz-server-side-encryption-aws-kms-key-id",
		} {
			if v := info.Metadata.Get(h); v != "" {
				id = v
				break
			}
		}
		if id == "" {
			res.Limitations = "The server reported aws:kms but returned no key id header, so this run proves the object is encrypted under a KMS key without identifying which one."
			res.logf("no key id header returned; encryption confirmed, key identity not")
		} else {
			res.logf("key id: %s", id)
			if !kmsKeyIDIsReplacement(id) {
				return res.fail("object is encrypted under key id %q, which is not the replacement key %q — Gate 22 requires new objects to use the replacement", id, expectedKMSKeyName)
			}
			res.logf("key id names the replacement key %s", expectedKMSKeyName)
		}
	case strings.EqualFold(sse, "AES256"):
		return res.fail("server reported AES256 (SSE-S3, no KMS): the object is encrypted but not under the replacement KMS key, so MINIO_KMS_SECRET_KEY is not in force")
	default:
		return res.fail("unexpected encryption type %q", sse)
	}

	// Encrypted at rest must still be transparent on read, or the gate has
	// traded a disclosure for a data-loss incident.
	obj, err := r.s3.GetObject(ctx, r.cfg.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return res.fail("get %s: %v", key, err)
	}
	hasher := sha256.New()
	n, err := io.Copy(hasher, obj)
	_ = obj.Close()
	if err != nil {
		return res.fail("read %s: %v", key, err)
	}
	if got := hex.EncodeToString(hasher.Sum(nil)); n != int64(len(payload)) || got != want {
		return res.fail("read back %d bytes sha256 %s, wrote %d bytes sha256 %s", n, got, len(payload), want)
	}
	res.logf("read back %d bytes, sha256 matches: encryption is transparent on read", n)

	written = append(written, objectFixture{key: key, size: int64(len(payload)), sha256: want})

	// Do not clobber a limitation the switch already recorded (the
	// no-key-id case), which is the weaker of the two outcomes.
	if res.Limitations == "" {
		res.Limitations = "Proves that a write the client did not ask to encrypt comes back encrypted under a KMS key whose id names the replacement, and that it reads back byte-identical. It does not prove the key material itself matches minio-kms-key.enc.yaml -- MinIO reports the key NAME, not a fingerprint -- and it says nothing about objects written before this key was activated."
	}
	return res.pass()
}
