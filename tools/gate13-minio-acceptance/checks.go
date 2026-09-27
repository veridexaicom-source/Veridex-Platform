package main

// checks returns the registry in the order the plan states the acceptance
// evidence. The order is load-bearing: G13-C5 verifies the instance G13-C4
// stopped, and G13-C6 verifies the corpus both of them wrote.
func checks() []check {
	return []check{
		{
			id:    "G13-C1",
			title: "Topology assertion: one server set, four pods, four distinct nodes, four unique non-Longhorn local paths",
			fn:    checkTopology,
		},
		{
			id:    "G13-C2",
			title: "Write, read and delete one object, verifying content on the way back",
			fn:    checkWriteReadDelete,
		},
		{
			id:    "G13-C3",
			title: "Multipart upload is composed of several parts and reads back byte-identical",
			fn:    checkMultipart,
		},
		{
			id:          "G13-C4",
			title:       "Hard-stop one instance during I/O; reads and writes continue on the survivors",
			destructive: true,
			fn:          checkHardStopDuringIO,
		},
		{
			id:          "G13-C5",
			title:       "The stopped instance is restored and the set regains write quorum",
			destructive: true,
			fn:          checkRestoreAndHeal,
		},
		{
			// Gate 22's step 7, not one of Gate 13's six. It lives in this
			// harness because this is the MinIO acceptance harness and the
			// check needs the same S3 client, CA and evidence plumbing.
			// "-check all" runs this registry in the order written here,
			// so it runs before G13-C6 and adds its object to that corpus.
			// An explicit -check list is sorted by id, which puts G13-C6
			// first; each check is self-contained, so nothing depends on it.
			id:    "G22-C7",
			title: "A write the client did not ask to encrypt comes back encrypted, and reads back intact",
			fn:    checkServerSideEncryption,
		},
		{
			// Gate 22 steps 2 and 6. Read-only, over every bucket, and
			// independent of every other check's output.
			id:    "G22-C2",
			title: "Every stored object version is plaintext or sealed under the replacement key; none depends on the disclosed key",
			fn:    checkKeyInventory,
		},
		{
			id:    "G22-C6",
			title: "Objects that predate the key change still read back in full",
			fn:    checkOldObjectsReadable,
		},
		{
			id:    "G13-C6",
			title: "Checksum and object count match across the failure and the recovery",
			fn:    checkChecksumAndCount,
		},
	}
}
