# Unit 15 — escrow media (USB) filesystem destroyed during a format attempt

Date: 2026-09-20. Recorded as a correction to an earlier statement in this session.

## What was stated, and why it was wrong

Immediately after a failed `Format-Volume` call against drive `D:`, this session reported that
"nothing was damaged". That statement was wrong. It was made after re-reading the volume but before
examining what the failed call had already done.

## What actually happened

An unelevated `Format-Volume -DriveLetter D -FileSystem NTFS -NewFileSystemLabel 'VERIDEX-REC'`
was run against the intended escrow USB volume. The call destroyed the existing FAT32 filesystem and
then failed with "Invalid Parameter" without creating the NTFS filesystem. Volume formatting on
Windows requires Administrator; the session was running as `LAPTOP-FT5K9L4J\Daniel`, not elevated,
and `elevated = False` was confirmed afterwards.

## Scope of loss — verified, not assumed

The volume contents were enumerated (including hidden and system items) immediately before the
attempt:

| Item | Size |
| --- | --- |
| `D:\System Volume Information\IndexerVolumeGuid` | 76 B |
| `D:\System Volume Information\WPSettings.dat` | 12 B |
| `D:\.dropbox.device` (Dropbox device marker) | 56 B |
| `D:\veridex-recovery\` (empty directory created earlier this session) | 0 B |

Total bytes in use: **98,304** — filesystem metadata only.

**No key material and no user data were lost.** No age key had ever been written to this volume; at
the time of the attempt no age key pair had been generated at all. The loss is limited to the FAT32
filesystem structures and the four metadata items above.

## State afterwards

- Disk 1, SanDisk Cruzer, USB, serial `200549634109D1334913`: Online, Healthy, MBR.
- Partition 1: **intact**, 7.45 GB, still typed `FAT32 XINT13`, still mapped to `D:`.
- Volume: RAW — `FileSystem` empty, `FileSystemType: Unknown`, `OperationalStatus: Unknown`,
  reported size 0, not writable.

The partition table survived. Remediation is a single format of the existing partition; no
repartition, initialize, clean, or recovery-software step is required or authorised.

## Remediation status

Open at the time of writing. Requires an elevated PowerShell session, which this session does not
have and did not attempt to obtain. Procedure of record: exit Dropbox fully, verify the target by
disk number, friendly name, bus type, partition style, partition number, drive letter and size, then
bind to the partition object and format it NTFS with label `VERIDEX-REC`, then verify the volume
reports NTFS / Healthy / OK before recreating `D:\veridex-recovery`.

## Consequence for the escrow plan

None to key custody: no key existed, so none was exposed or lost. The incidental effect is that the
`.dropbox.device` marker is gone. That does not resolve the underlying question, because Dropbox
remained running (8 processes) and may re-tag the volume when it is next inserted. The removable
import setting could not be read: `config.dbx` is encrypted, and the only available evidence is
behavioural -- `instance1\photo.dbx` was written at 18:41:16, two seconds before the marker appeared
at 18:41:18, which indicates the import subsystem engaged with the volume on insertion rather than
being dormant.
