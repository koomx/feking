package response

import (
	"github.com/koomx/feking/server/plugin/dataset/model/response"
	"github.com/koomx/feking/server/plugin/report/model"
	reportReq "github.com/koomx/feking/server/plugin/report/model/request"
	"time"
)

type RevisionSummary struct {
	ID            uint       `json:"ID"`
	Revision      int        `json:"revision"`
	SchemaVersion int        `json:"schemaVersion"`
	ContractHash  string     `json:"contractHash"`
	AuthorUserID  uint       `json:"authorUserID"`
	PublishedAt   *time.Time `json:"publishedAt"`
	CreatedAt     time.Time  `json:"createdAt"`
}

type ReportDetail struct {
	Report     model.Report         `json:"report"`
	Revision   *model.Revision      `json:"revision,omitempty"`
	Definition reportReq.Definition `json:"definition"`
}

type BlockResult struct {
	Key    string                 `json:"key"`
	Type   string                 `json:"type"`
	Title  string                 `json:"title"`
	Chart  reportReq.ChartConfig  `json:"chart"`
	Result response.DatasetResult `json:"result"`
	Error  string                 `json:"error,omitempty"`
}

type PreviewResult struct {
	ReportID   uint          `json:"reportID"`
	RevisionID uint          `json:"revisionID"`
	Blocks     []BlockResult `json:"blocks"`
}
