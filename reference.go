package main

import "fmt"

// Source types for multi-source merge
var timelineSources = []string{"fs-walk", "bodyfile", "prefetch", "lnk", "registry", "evtx-lite", "browser", "syslog", "auth.log", "auditd", "plutil", "mdworker", "usnjrnl", "shellbags", "jump-lists", "recycle-bin", "amcache", "shimcache", "srudb", "wer"}

func timelineSourceRows() [][]string {
	rows := [][]string{}
	for i, s := range timelineSources {
		rows = append(rows, []string{fmt.Sprintf("%d", i+1), s, "supported-merge-hint"})
	}
	return rows
}

func bodyfieldDoc_MD5() string { return "bodyfile field: MD5" }

func bodyfieldDoc_name() string { return "bodyfile field: name" }

func bodyfieldDoc_inode() string { return "bodyfile field: inode" }

func bodyfieldDoc_mode() string { return "bodyfile field: mode" }

func bodyfieldDoc_UID() string { return "bodyfile field: UID" }

func bodyfieldDoc_GID() string { return "bodyfile field: GID" }

func bodyfieldDoc_size() string { return "bodyfile field: size" }

func bodyfieldDoc_atime() string { return "bodyfile field: atime" }

func bodyfieldDoc_mtime() string { return "bodyfile field: mtime" }

func bodyfieldDoc_ctime() string { return "bodyfile field: ctime" }

func bodyfieldDoc_crtime() string { return "bodyfile field: crtime" }

func allBodyfieldDocs() []string {
	return []string{

		bodyfieldDoc_MD5(),

		bodyfieldDoc_name(),

		bodyfieldDoc_inode(),

		bodyfieldDoc_mode(),

		bodyfieldDoc_UID(),

		bodyfieldDoc_GID(),

		bodyfieldDoc_size(),

		bodyfieldDoc_atime(),

		bodyfieldDoc_mtime(),

		bodyfieldDoc_ctime(),

		bodyfieldDoc_crtime(),
	}
}

// ---- Bulk domain table for TLArt ----
type TLArtEntry struct{ ID, A, B, Desc string }

var TLArtTable = []TLArtEntry{
	{"MFT-000", "NTFS", "$MFT records", "File create/modify via SI/FN variant 0"},
	{"USN-001", "NTFS", "USN Journal", "Change journal reasons variant 1"},
	{"Prefetch-002", "Windows", "*.pf", "Evidence of execution variant 2"},
	{"Amcache-003", "Windows", "Amcache.hve", "Program inventory variant 3"},
	{"Shimcache-004", "Windows", "AppCompatCache", "Execution hints variant 4"},
	{"LNK-005", "Windows", "*.lnk", "Shortcut MACB + target variant 5"},
	{"JumpList-006", "Windows", "AutomaticDestinations", "Recent files variant 6"},
	{"Shellbag-007", "Windows", "UsrClass.dat", "Folder view evidence variant 7"},
	{"Registry-008", "Windows", "SYSTEM/SOFTWARE", "Key timestamps variant 8"},
	{"EVTX-009", "Windows", "*.evtx", "Event log records variant 9"},
	{"SRUDB-010", "Windows", "SRUDB.dat", "Network/app usage variant 10"},
	{"Browser-011", "Cross", "History/Downloads", "Web activity variant 11"},
	{"Email-012", "Cross", "MBOX/PST/OST", "Message timestamps variant 12"},
	{"Syslog-013", "Linux", "/var/log/syslog", "System events variant 13"},
	{"Auth-014", "Linux", "auth.log/secure", "Auth events variant 14"},
	{"Auditd-015", "Linux", "audit.log", "Syscall audit variant 15"},
	{"Journald-016", "Linux", "journal", "Binary journal variant 16"},
	{"macOS-017", "macOS", "Unified logs", "log show output variant 17"},
	{"FSEvents-018", "macOS", "FSEvents store", "Directory changes variant 18"},
	{"Quarantine-019", "macOS", "QuarantineEvents", "Download provenance variant 19"},
	{"MFT-020", "NTFS", "$MFT records", "File create/modify via SI/FN variant 20"},
	{"USN-021", "NTFS", "USN Journal", "Change journal reasons variant 21"},
	{"Prefetch-022", "Windows", "*.pf", "Evidence of execution variant 22"},
	{"Amcache-023", "Windows", "Amcache.hve", "Program inventory variant 23"},
	{"Shimcache-024", "Windows", "AppCompatCache", "Execution hints variant 24"},
	{"LNK-025", "Windows", "*.lnk", "Shortcut MACB + target variant 25"},
	{"JumpList-026", "Windows", "AutomaticDestinations", "Recent files variant 26"},
	{"Shellbag-027", "Windows", "UsrClass.dat", "Folder view evidence variant 27"},
	{"Registry-028", "Windows", "SYSTEM/SOFTWARE", "Key timestamps variant 28"},
	{"EVTX-029", "Windows", "*.evtx", "Event log records variant 29"},
	{"SRUDB-030", "Windows", "SRUDB.dat", "Network/app usage variant 30"},
	{"Browser-031", "Cross", "History/Downloads", "Web activity variant 31"},
	{"Email-032", "Cross", "MBOX/PST/OST", "Message timestamps variant 32"},
	{"Syslog-033", "Linux", "/var/log/syslog", "System events variant 33"},
	{"Auth-034", "Linux", "auth.log/secure", "Auth events variant 34"},
	{"Auditd-035", "Linux", "audit.log", "Syscall audit variant 35"},
	{"Journald-036", "Linux", "journal", "Binary journal variant 36"},
	{"macOS-037", "macOS", "Unified logs", "log show output variant 37"},
	{"FSEvents-038", "macOS", "FSEvents store", "Directory changes variant 38"},
	{"Quarantine-039", "macOS", "QuarantineEvents", "Download provenance variant 39"},
	{"MFT-040", "NTFS", "$MFT records", "File create/modify via SI/FN variant 40"},
	{"USN-041", "NTFS", "USN Journal", "Change journal reasons variant 41"},
	{"Prefetch-042", "Windows", "*.pf", "Evidence of execution variant 42"},
	{"Amcache-043", "Windows", "Amcache.hve", "Program inventory variant 43"},
	{"Shimcache-044", "Windows", "AppCompatCache", "Execution hints variant 44"},
	{"LNK-045", "Windows", "*.lnk", "Shortcut MACB + target variant 45"},
	{"JumpList-046", "Windows", "AutomaticDestinations", "Recent files variant 46"},
	{"Shellbag-047", "Windows", "UsrClass.dat", "Folder view evidence variant 47"},
	{"Registry-048", "Windows", "SYSTEM/SOFTWARE", "Key timestamps variant 48"},
	{"EVTX-049", "Windows", "*.evtx", "Event log records variant 49"},
	{"SRUDB-050", "Windows", "SRUDB.dat", "Network/app usage variant 50"},
	{"Browser-051", "Cross", "History/Downloads", "Web activity variant 51"},
	{"Email-052", "Cross", "MBOX/PST/OST", "Message timestamps variant 52"},
	{"Syslog-053", "Linux", "/var/log/syslog", "System events variant 53"},
	{"Auth-054", "Linux", "auth.log/secure", "Auth events variant 54"},
	{"Auditd-055", "Linux", "audit.log", "Syscall audit variant 55"},
	{"Journald-056", "Linux", "journal", "Binary journal variant 56"},
	{"macOS-057", "macOS", "Unified logs", "log show output variant 57"},
	{"FSEvents-058", "macOS", "FSEvents store", "Directory changes variant 58"},
	{"Quarantine-059", "macOS", "QuarantineEvents", "Download provenance variant 59"},
	{"MFT-060", "NTFS", "$MFT records", "File create/modify via SI/FN variant 60"},
	{"USN-061", "NTFS", "USN Journal", "Change journal reasons variant 61"},
	{"Prefetch-062", "Windows", "*.pf", "Evidence of execution variant 62"},
	{"Amcache-063", "Windows", "Amcache.hve", "Program inventory variant 63"},
	{"Shimcache-064", "Windows", "AppCompatCache", "Execution hints variant 64"},
	{"LNK-065", "Windows", "*.lnk", "Shortcut MACB + target variant 65"},
	{"JumpList-066", "Windows", "AutomaticDestinations", "Recent files variant 66"},
	{"Shellbag-067", "Windows", "UsrClass.dat", "Folder view evidence variant 67"},
	{"Registry-068", "Windows", "SYSTEM/SOFTWARE", "Key timestamps variant 68"},
	{"EVTX-069", "Windows", "*.evtx", "Event log records variant 69"},
	{"SRUDB-070", "Windows", "SRUDB.dat", "Network/app usage variant 70"},
	{"Browser-071", "Cross", "History/Downloads", "Web activity variant 71"},
	{"Email-072", "Cross", "MBOX/PST/OST", "Message timestamps variant 72"},
	{"Syslog-073", "Linux", "/var/log/syslog", "System events variant 73"},
	{"Auth-074", "Linux", "auth.log/secure", "Auth events variant 74"},
	{"Auditd-075", "Linux", "audit.log", "Syscall audit variant 75"},
	{"Journald-076", "Linux", "journal", "Binary journal variant 76"},
	{"macOS-077", "macOS", "Unified logs", "log show output variant 77"},
	{"FSEvents-078", "macOS", "FSEvents store", "Directory changes variant 78"},
	{"Quarantine-079", "macOS", "QuarantineEvents", "Download provenance variant 79"},
	{"MFT-080", "NTFS", "$MFT records", "File create/modify via SI/FN variant 80"},
	{"USN-081", "NTFS", "USN Journal", "Change journal reasons variant 81"},
	{"Prefetch-082", "Windows", "*.pf", "Evidence of execution variant 82"},
	{"Amcache-083", "Windows", "Amcache.hve", "Program inventory variant 83"},
	{"Shimcache-084", "Windows", "AppCompatCache", "Execution hints variant 84"},
	{"LNK-085", "Windows", "*.lnk", "Shortcut MACB + target variant 85"},
	{"JumpList-086", "Windows", "AutomaticDestinations", "Recent files variant 86"},
	{"Shellbag-087", "Windows", "UsrClass.dat", "Folder view evidence variant 87"},
	{"Registry-088", "Windows", "SYSTEM/SOFTWARE", "Key timestamps variant 88"},
	{"EVTX-089", "Windows", "*.evtx", "Event log records variant 89"},
	{"SRUDB-090", "Windows", "SRUDB.dat", "Network/app usage variant 90"},
	{"Browser-091", "Cross", "History/Downloads", "Web activity variant 91"},
	{"Email-092", "Cross", "MBOX/PST/OST", "Message timestamps variant 92"},
	{"Syslog-093", "Linux", "/var/log/syslog", "System events variant 93"},
	{"Auth-094", "Linux", "auth.log/secure", "Auth events variant 94"},
	{"Auditd-095", "Linux", "audit.log", "Syscall audit variant 95"},
	{"Journald-096", "Linux", "journal", "Binary journal variant 96"},
	{"macOS-097", "macOS", "Unified logs", "log show output variant 97"},
	{"FSEvents-098", "macOS", "FSEvents store", "Directory changes variant 98"},
	{"Quarantine-099", "macOS", "QuarantineEvents", "Download provenance variant 99"},
	{"MFT-100", "NTFS", "$MFT records", "File create/modify via SI/FN variant 100"},
	{"USN-101", "NTFS", "USN Journal", "Change journal reasons variant 101"},
	{"Prefetch-102", "Windows", "*.pf", "Evidence of execution variant 102"},
	{"Amcache-103", "Windows", "Amcache.hve", "Program inventory variant 103"},
	{"Shimcache-104", "Windows", "AppCompatCache", "Execution hints variant 104"},
	{"LNK-105", "Windows", "*.lnk", "Shortcut MACB + target variant 105"},
	{"JumpList-106", "Windows", "AutomaticDestinations", "Recent files variant 106"},
	{"Shellbag-107", "Windows", "UsrClass.dat", "Folder view evidence variant 107"},
	{"Registry-108", "Windows", "SYSTEM/SOFTWARE", "Key timestamps variant 108"},
	{"EVTX-109", "Windows", "*.evtx", "Event log records variant 109"},
	{"SRUDB-110", "Windows", "SRUDB.dat", "Network/app usage variant 110"},
	{"Browser-111", "Cross", "History/Downloads", "Web activity variant 111"},
	{"Email-112", "Cross", "MBOX/PST/OST", "Message timestamps variant 112"},
	{"Syslog-113", "Linux", "/var/log/syslog", "System events variant 113"},
	{"Auth-114", "Linux", "auth.log/secure", "Auth events variant 114"},
	{"Auditd-115", "Linux", "audit.log", "Syscall audit variant 115"},
	{"Journald-116", "Linux", "journal", "Binary journal variant 116"},
	{"macOS-117", "macOS", "Unified logs", "log show output variant 117"},
	{"FSEvents-118", "macOS", "FSEvents store", "Directory changes variant 118"},
	{"Quarantine-119", "macOS", "QuarantineEvents", "Download provenance variant 119"},
}

func TLArtRows() [][]string {
	rows := [][]string{}
	for _, e := range TLArtTable {
		rows = append(rows, []string{e.ID, e.A, e.B, truncate(e.Desc, 40)})
	}
	return rows
}

type USNReasonEntry struct{ ID, A, B, Desc string }

var USNReasonTable = []USNReasonEntry{
	{"USN_000", "DATA_OVERWRITE", "0x00000001", "USN Journal reason bit for DATA_OVERWRITE"},
	{"USN_001", "DATA_EXTEND", "0x00000002", "USN Journal reason bit for DATA_EXTEND"},
	{"USN_002", "DATA_TRUNCATION", "0x00000004", "USN Journal reason bit for DATA_TRUNCATION"},
	{"USN_003", "NAMED_DATA_OVERWRITE", "0x00000008", "USN Journal reason bit for NAMED_DATA_OVERWRITE"},
	{"USN_004", "NAMED_DATA_EXTEND", "0x00000010", "USN Journal reason bit for NAMED_DATA_EXTEND"},
	{"USN_005", "FILE_CREATE", "0x00000020", "USN Journal reason bit for FILE_CREATE"},
	{"USN_006", "FILE_DELETE", "0x00000040", "USN Journal reason bit for FILE_DELETE"},
	{"USN_007", "EA_CHANGE", "0x00000080", "USN Journal reason bit for EA_CHANGE"},
	{"USN_008", "SECURITY_CHANGE", "0x00000100", "USN Journal reason bit for SECURITY_CHANGE"},
	{"USN_009", "RENAME_OLD_NAME", "0x00000200", "USN Journal reason bit for RENAME_OLD_NAME"},
	{"USN_010", "RENAME_NEW_NAME", "0x00000400", "USN Journal reason bit for RENAME_NEW_NAME"},
	{"USN_011", "INDEXABLE_CHANGE", "0x00000800", "USN Journal reason bit for INDEXABLE_CHANGE"},
	{"USN_012", "BASIC_INFO_CHANGE", "0x00001000", "USN Journal reason bit for BASIC_INFO_CHANGE"},
	{"USN_013", "HARD_LINK_CHANGE", "0x00002000", "USN Journal reason bit for HARD_LINK_CHANGE"},
	{"USN_014", "COMPRESSION_CHANGE", "0x00004000", "USN Journal reason bit for COMPRESSION_CHANGE"},
	{"USN_015", "ENCRYPTION_CHANGE", "0x00008000", "USN Journal reason bit for ENCRYPTION_CHANGE"},
	{"USN_016", "OBJECT_ID_CHANGE", "0x00010000", "USN Journal reason bit for OBJECT_ID_CHANGE"},
	{"USN_017", "REPARSE_POINT_CHANGE", "0x00020000", "USN Journal reason bit for REPARSE_POINT_CHANGE"},
	{"USN_018", "STREAM_CHANGE", "0x00040000", "USN Journal reason bit for STREAM_CHANGE"},
	{"USN_019", "TRANSACTED_CHANGE", "0x00080000", "USN Journal reason bit for TRANSACTED_CHANGE"},
	{"USN_020", "CLOSE", "0x00000001", "USN Journal reason bit for CLOSE"},
	{"USN_021", "DATA_OVERWRITE", "0x00000002", "USN Journal reason bit for DATA_OVERWRITE"},
	{"USN_022", "DATA_EXTEND", "0x00000004", "USN Journal reason bit for DATA_EXTEND"},
	{"USN_023", "DATA_TRUNCATION", "0x00000008", "USN Journal reason bit for DATA_TRUNCATION"},
	{"USN_024", "NAMED_DATA_OVERWRITE", "0x00000010", "USN Journal reason bit for NAMED_DATA_OVERWRITE"},
	{"USN_025", "NAMED_DATA_EXTEND", "0x00000020", "USN Journal reason bit for NAMED_DATA_EXTEND"},
	{"USN_026", "FILE_CREATE", "0x00000040", "USN Journal reason bit for FILE_CREATE"},
	{"USN_027", "FILE_DELETE", "0x00000080", "USN Journal reason bit for FILE_DELETE"},
	{"USN_028", "EA_CHANGE", "0x00000100", "USN Journal reason bit for EA_CHANGE"},
	{"USN_029", "SECURITY_CHANGE", "0x00000200", "USN Journal reason bit for SECURITY_CHANGE"},
	{"USN_030", "RENAME_OLD_NAME", "0x00000400", "USN Journal reason bit for RENAME_OLD_NAME"},
	{"USN_031", "RENAME_NEW_NAME", "0x00000800", "USN Journal reason bit for RENAME_NEW_NAME"},
	{"USN_032", "INDEXABLE_CHANGE", "0x00001000", "USN Journal reason bit for INDEXABLE_CHANGE"},
	{"USN_033", "BASIC_INFO_CHANGE", "0x00002000", "USN Journal reason bit for BASIC_INFO_CHANGE"},
	{"USN_034", "HARD_LINK_CHANGE", "0x00004000", "USN Journal reason bit for HARD_LINK_CHANGE"},
	{"USN_035", "COMPRESSION_CHANGE", "0x00008000", "USN Journal reason bit for COMPRESSION_CHANGE"},
	{"USN_036", "ENCRYPTION_CHANGE", "0x00010000", "USN Journal reason bit for ENCRYPTION_CHANGE"},
	{"USN_037", "OBJECT_ID_CHANGE", "0x00020000", "USN Journal reason bit for OBJECT_ID_CHANGE"},
	{"USN_038", "REPARSE_POINT_CHANGE", "0x00040000", "USN Journal reason bit for REPARSE_POINT_CHANGE"},
	{"USN_039", "STREAM_CHANGE", "0x00080000", "USN Journal reason bit for STREAM_CHANGE"},
	{"USN_040", "TRANSACTED_CHANGE", "0x00000001", "USN Journal reason bit for TRANSACTED_CHANGE"},
	{"USN_041", "CLOSE", "0x00000002", "USN Journal reason bit for CLOSE"},
	{"USN_042", "DATA_OVERWRITE", "0x00000004", "USN Journal reason bit for DATA_OVERWRITE"},
	{"USN_043", "DATA_EXTEND", "0x00000008", "USN Journal reason bit for DATA_EXTEND"},
	{"USN_044", "DATA_TRUNCATION", "0x00000010", "USN Journal reason bit for DATA_TRUNCATION"},
	{"USN_045", "NAMED_DATA_OVERWRITE", "0x00000020", "USN Journal reason bit for NAMED_DATA_OVERWRITE"},
	{"USN_046", "NAMED_DATA_EXTEND", "0x00000040", "USN Journal reason bit for NAMED_DATA_EXTEND"},
	{"USN_047", "FILE_CREATE", "0x00000080", "USN Journal reason bit for FILE_CREATE"},
	{"USN_048", "FILE_DELETE", "0x00000100", "USN Journal reason bit for FILE_DELETE"},
	{"USN_049", "EA_CHANGE", "0x00000200", "USN Journal reason bit for EA_CHANGE"},
	{"USN_050", "SECURITY_CHANGE", "0x00000400", "USN Journal reason bit for SECURITY_CHANGE"},
	{"USN_051", "RENAME_OLD_NAME", "0x00000800", "USN Journal reason bit for RENAME_OLD_NAME"},
	{"USN_052", "RENAME_NEW_NAME", "0x00001000", "USN Journal reason bit for RENAME_NEW_NAME"},
	{"USN_053", "INDEXABLE_CHANGE", "0x00002000", "USN Journal reason bit for INDEXABLE_CHANGE"},
	{"USN_054", "BASIC_INFO_CHANGE", "0x00004000", "USN Journal reason bit for BASIC_INFO_CHANGE"},
	{"USN_055", "HARD_LINK_CHANGE", "0x00008000", "USN Journal reason bit for HARD_LINK_CHANGE"},
	{"USN_056", "COMPRESSION_CHANGE", "0x00010000", "USN Journal reason bit for COMPRESSION_CHANGE"},
	{"USN_057", "ENCRYPTION_CHANGE", "0x00020000", "USN Journal reason bit for ENCRYPTION_CHANGE"},
	{"USN_058", "OBJECT_ID_CHANGE", "0x00040000", "USN Journal reason bit for OBJECT_ID_CHANGE"},
	{"USN_059", "REPARSE_POINT_CHANGE", "0x00080000", "USN Journal reason bit for REPARSE_POINT_CHANGE"},
	{"USN_060", "STREAM_CHANGE", "0x00000001", "USN Journal reason bit for STREAM_CHANGE"},
	{"USN_061", "TRANSACTED_CHANGE", "0x00000002", "USN Journal reason bit for TRANSACTED_CHANGE"},
	{"USN_062", "CLOSE", "0x00000004", "USN Journal reason bit for CLOSE"},
	{"USN_063", "DATA_OVERWRITE", "0x00000008", "USN Journal reason bit for DATA_OVERWRITE"},
	{"USN_064", "DATA_EXTEND", "0x00000010", "USN Journal reason bit for DATA_EXTEND"},
	{"USN_065", "DATA_TRUNCATION", "0x00000020", "USN Journal reason bit for DATA_TRUNCATION"},
	{"USN_066", "NAMED_DATA_OVERWRITE", "0x00000040", "USN Journal reason bit for NAMED_DATA_OVERWRITE"},
	{"USN_067", "NAMED_DATA_EXTEND", "0x00000080", "USN Journal reason bit for NAMED_DATA_EXTEND"},
	{"USN_068", "FILE_CREATE", "0x00000100", "USN Journal reason bit for FILE_CREATE"},
	{"USN_069", "FILE_DELETE", "0x00000200", "USN Journal reason bit for FILE_DELETE"},
	{"USN_070", "EA_CHANGE", "0x00000400", "USN Journal reason bit for EA_CHANGE"},
	{"USN_071", "SECURITY_CHANGE", "0x00000800", "USN Journal reason bit for SECURITY_CHANGE"},
	{"USN_072", "RENAME_OLD_NAME", "0x00001000", "USN Journal reason bit for RENAME_OLD_NAME"},
	{"USN_073", "RENAME_NEW_NAME", "0x00002000", "USN Journal reason bit for RENAME_NEW_NAME"},
	{"USN_074", "INDEXABLE_CHANGE", "0x00004000", "USN Journal reason bit for INDEXABLE_CHANGE"},
	{"USN_075", "BASIC_INFO_CHANGE", "0x00008000", "USN Journal reason bit for BASIC_INFO_CHANGE"},
	{"USN_076", "HARD_LINK_CHANGE", "0x00010000", "USN Journal reason bit for HARD_LINK_CHANGE"},
	{"USN_077", "COMPRESSION_CHANGE", "0x00020000", "USN Journal reason bit for COMPRESSION_CHANGE"},
	{"USN_078", "ENCRYPTION_CHANGE", "0x00040000", "USN Journal reason bit for ENCRYPTION_CHANGE"},
	{"USN_079", "OBJECT_ID_CHANGE", "0x00080000", "USN Journal reason bit for OBJECT_ID_CHANGE"},
}

func USNReasonRows() [][]string {
	rows := [][]string{}
	for _, e := range USNReasonTable {
		rows = append(rows, []string{e.ID, e.A, e.B, truncate(e.Desc, 40)})
	}
	return rows
}
