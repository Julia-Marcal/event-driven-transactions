package dto

type AccountURI struct {
	AccountID string `uri:"accountId" binding:"required"`
}

type StatementQuery struct {
	From string `form:"from" binding:"omitempty"`
	To   string `form:"to" binding:"omitempty"`
}
