package tldp

// HOWTO is a Linux Documentation Project HOWTO guide.
type HOWTO struct {
	Rank  int    `json:"rank"`
	Name  string `json:"name"`  // short name from link text
	Title string `json:"title"` // full title from CITETITLE
	URL   string `json:"url"`
}
