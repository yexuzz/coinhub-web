package dto

type OperationListQuery struct {
	UserID        string `json:"userId" form:"userId"`
	OperationType int    `json:"operationType" form:"operationType"`
	Status        int    `json:"status" form:"status"`
	StartTime     int64  `json:"startTime" form:"startTime"`
	EndTime       int64  `json:"endTime" form:"endTime"`
	Page          int    `json:"page" form:"page"`
	Size          int    `json:"size" form:"size"`
}
