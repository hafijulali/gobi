package filebrowser

type FileItem struct {
	Path      string `json:"path"`
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	Extension string `json:"extension"`
	Modified  string `json:"modified"`
	Mode      uint32 `json:"mode"`
	IsDir     bool   `json:"isDir"`
	IsSymlink bool   `json:"isSymlink"`
	Type      string `json:"type"`
}

type ListingResponse struct {
	FileItem            // Embed FileItem for the current directory's metadata
	Items    []FileItem `json:"items"`
	NumDirs  int        `json:"numDirs"`
	NumFiles int        `json:"numFiles"`
	Sorting  struct {
		By  string `json:"by"`
		Asc bool   `json:"asc"`
	} `json:"sorting"`
}
