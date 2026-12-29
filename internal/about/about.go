package about

// Info is what the About panel says.
type Info struct {
	Name        string
	Version     string
	Build       string // shown in brackets after Version; left out when empty
	Description string
	URL         string
}
