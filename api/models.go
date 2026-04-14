package api

// Member represents a V2EX user profile
type Member struct {
	ID         int    `json:"id"`
	Username   string `json:"username"`
	URL        string `json:"url"`
	Website    string `json:"website"`
	Twitter    string `json:"twitter"`
	Psnp       string `json:"psn"`
	GitHub     string `json:"github"`
	Btc        string `json:"btc"`
	Location   string `json:"location"`
	Tagline    string `json:"tagline"`
	Bio        string `json:"bio"`
	Avatar     string `json:"avatar"`
	AvatarMini string `json:"avatar_mini"`
	Status     string `json:"status"`
	Created    int    `json:"created"`
}

// Node represents a V2EX forum node/category
type Node struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	URL          string `json:"url"`
	Title        string `json:"title"`
	TitleAlt     string `json:"title_alt"`
	Topics       int    `json:"topics"`
	Friends      int    `json:"friends"`
	Header       string `json:"header"`
	Footer       string `json:"footer"`
	Created      int    `json:"created"`
	AvatarMini   string `json:"avatar_mini"`
	AvatarNormal string `json:"avatar_normal"`
	AvatarLarge  string `json:"avatar_large"`
}

// Topic represents a V2EX forum topic (used in topic list)
type Topic struct {
	ID              int     `json:"id"`
	URL             string  `json:"url"`
	Title           string  `json:"title"`
	Content         string  `json:"content"`
	ContentRendered string  `json:"content_rendered"`
	Syntax          int     `json:"syntax"`
	Replies         int     `json:"replies"`
	Stars           int     `json:"stars"`
	Thanks          int     `json:"thanks"`
	LastReplyBy     string  `json:"last_reply_by"`
	Member          *Member `json:"member"`
	Node            *Node   `json:"node"`
	Created         int     `json:"created"`
	LastModified    int     `json:"last_modified"`
	LastTouched     int     `json:"last_touched"`
}

// TopicListItem represents a topic in list view (without member/node objects)
type TopicListItem struct {
	ID              int    `json:"id"`
	URL             string `json:"url"`
	Title           string `json:"title"`
	Content         string `json:"content"`
	ContentRendered string `json:"content_rendered"`
	Syntax          int    `json:"syntax"`
	Replies         int    `json:"replies"`
	Stars           int    `json:"stars"`
	Thanks          int    `json:"thanks"`
	LastReplyBy     string `json:"last_reply_by"`
	Created         int    `json:"created"`
	LastModified    int    `json:"last_modified"`
	LastTouched     int    `json:"last_touched"`
}

// Reply represents a reply to a topic
type Reply struct {
	ID              int     `json:"id"`
	Content         string  `json:"content"`
	ContentRendered string  `json:"content_rendered"`
	Member          *Member `json:"member"`
	Created         int     `json:"created"`
	LastModified    int     `json:"last_modified"`
}

// Notification represents a V2EX notification
type Notification struct {
	ID      int     `json:"id"`
	Content string  `json:"content"`
	Member  *Member `json:"member"`
	Created int     `json:"created"`
}

// Token represents a V2EX API token
type Token struct {
	ID         string `json:"id"`
	Scope      string `json:"scope"`
	Expiration int    `json:"expiration"`
	Created    int    `json:"created"`
}

// PaginationResponse wraps paginated API responses
type PaginationResponse struct {
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}
