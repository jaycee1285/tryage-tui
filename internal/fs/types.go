package fs

// EntryType indicates whether an entry is a file or directory
type EntryType int

const (
	TypeFile EntryType = iota
	TypeDir
)

// Entry represents a file or directory in a listing
type Entry struct {
	Name  string
	Type  EntryType
	Size  int64
	IsDir bool
}

// Operation represents a pending copy or move operation
type Operation struct {
	SourcePath string
	DestPath   string
	Type       EntryType
	IsMove     bool
}
