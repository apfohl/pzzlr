package ipc

type TaskOutput struct {
	Parts []PartResult `json:"parts"`
}

type PartResult struct {
	Name     string `json:"name"`
	Solution string `json:"solution"`
	Duration int64  `json:"duration"`
}
