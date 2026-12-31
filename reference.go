package main

// What the tool reads.
func timelineSourceRows() [][]string {
	return [][]string{
		{"1", "folder", "every file and folder below it, times from the file system"},
		{"2", "bodyfile", "Sleuth Kit format, for example from fls -m"},
	}
}

// Fields of a bodyfile line, in their order.
func allBodyfieldDocs() [][]string {
	return [][]string{
		{"1", "MD5", "hash of the content, 0 when not calculated"},
		{"2", "name", "full path"},
		{"3", "inode", "number of the file in its file system"},
		{"4", "mode", "type and permissions, r/rrwxr-xr-x"},
		{"5", "UID", "number of the owner"},
		{"6", "GID", "number of the group"},
		{"7", "size", "bytes"},
		{"8", "atime", "last read, seconds since 1970"},
		{"9", "mtime", "last change of the content"},
		{"10", "ctime", "last change of name, owner or mode"},
		{"11", "crtime", "birth, 0 when the file system does not store it"},
	}
}
