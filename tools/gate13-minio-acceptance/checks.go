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
			id:    "G13-C6",
			title: "Checksum and object count match across the failure and the recovery",
			fn:    checkChecksumAndCount,
		},
	}
}
