package notify

type Notification struct {
	Title string `json:"title"`
	Body  string `json:"message"`
	Delay int    `json:"delay"`
}
