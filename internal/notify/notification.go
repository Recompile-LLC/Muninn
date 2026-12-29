package notify

type Notification struct {
	Title   string `json:"title"`
	Message string `json:"message"`
	Delay   int    `json:"delay"`
}
