package main

import (
	"context"
	"errors"
	"os"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// The bucket and endpoint of kubernetes/platform/databases/cluster/
// 11-objectstore.yaml. main's WAL lives under
// <destinationPath>/<serverName>/wals/<timeline+log>/<segment>[.gz].
const (
	b2Endpoint   = "s3.us-east-005.backblazeb2.com"
	b2Bucket     = "veridex-cnpg-backup"
	b2WALPrefix  = "main/main/wals/"
	b2DestPath   = "s3://veridex-cnpg-backup/main"
	envB2KeyID   = "G14_B2_RESTORE_KEY_ID"
	envB2KeyBody = "G14_B2_RESTORE_KEY"
)

type object struct {
	Key  string
	Size int64
}

// lister lists the backup bucket. The production implementation holds the
// operator's read-only restore key and nothing else.
type lister interface {
	List(ctx context.Context, prefix string) ([]object, error)
}

type b2Lister struct{ c *minio.Client }

// restoreKey reads the read-only restore key from the environment. It is
// never taken from a flag and never printed.
func restoreKey() (id, secret string, err error) {
	id, secret = os.Getenv(envB2KeyID), os.Getenv(envB2KeyBody)
	if id == "" || secret == "" {
		return "", "", errors.New(envB2KeyID + " and " + envB2KeyBody + " must hold the veridex-cnpg-backup-restore key")
	}
	return id, secret, nil
}

func newB2Lister() (*b2Lister, error) {
	id, secret, err := restoreKey()
	if err != nil {
		return nil, err
	}
	c, err := minio.New(b2Endpoint, &minio.Options{Creds: credentials.NewStaticV4(id, secret, ""), Secure: true})
	if err != nil {
		return nil, err
	}
	return &b2Lister{c: c}, nil
}

func (b *b2Lister) List(ctx context.Context, prefix string) ([]object, error) {
	var out []object
	for o := range b.c.ListObjects(ctx, b2Bucket, minio.ListObjectsOptions{Prefix: prefix, Recursive: true}) {
		if o.Err != nil {
			return nil, o.Err
		}
		out = append(out, object{Key: o.Key, Size: o.Size})
	}
	return out, nil
}

// walKeyPrefix is where barman-cloud archives segment w (24 hex chars).
func walKeyPrefix(w string) string {
	return walKeyPrefixIn(b2WALPrefix, w)
}

// walKeyPrefixIn is walKeyPrefix under another server's WAL prefix.
func walKeyPrefixIn(walBase, w string) string {
	return walBase + w[:16] + "/" + w
}
