package github

import "time"

// --- GraphQL request / response types for Discussions ---

type graphQLRequest struct {
	Query     string      `json:"query"`
	Variables graphQLVars `json:"variables"`
}

type graphQLVars struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Number int    `json:"number"`
}

type discussionResponse struct {
	Data struct {
		Repository struct {
			Discussion discussionData `json:"discussion"`
		} `json:"repository"`
	} `json:"data"`
	Errors []graphQLError `json:"errors,omitempty"`
}

type graphQLError struct {
	Message string `json:"message"`
}

type discussionData struct {
	Title     string           `json:"title"`
	Body      string           `json:"body"`
	Author    authorData       `json:"author"`
	CreatedAt time.Time        `json:"createdAt"`
	UpdatedAt time.Time        `json:"updatedAt"`
	Category  categoryData     `json:"category"`
	Answer    *answerData      `json:"answer"`
	Comments  commentsConn     `json:"comments"`
	Reactions reactionGroupData `json:"reactions"`
}

type authorData struct {
	Login string `json:"login"`
}

type categoryData struct {
	Name string `json:"name"`
}

type answerData struct {
	Body      string     `json:"body"`
	Author    authorData `json:"author"`
	CreatedAt time.Time  `json:"createdAt"`
}

type commentsConn struct {
	Nodes    []commentData `json:"nodes"`
	PageInfo pageInfoData  `json:"pageInfo"`
}

type commentData struct {
	Body      string            `json:"body"`
	Author    authorData        `json:"author"`
	CreatedAt time.Time         `json:"createdAt"`
	Reactions reactionGroupData `json:"reactions"`
}

type pageInfoData struct {
	HasNextPage bool   `json:"hasNextPage"`
	EndCursor   string `json:"endCursor"`
}

type reactionGroupData struct {
	ThumbsUp   int `json:"THUMBS_UP"`
	ThumbsDown int `json:"THUMBS_DOWN"`
	Laugh      int `json:"LAUGH"`
	Hooray     int `json:"HOORAY"`
	Confused   int `json:"CONFUSED"`
	Heart      int `json:"HEART"`
	Rocket     int `json:"ROCKET"`
	Eyes       int `json:"EYES"`
}
