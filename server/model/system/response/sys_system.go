package response

import "github.com/koomx/feking/server/config"

type SysConfigResponse struct {
	Config config.Server `json:"config"`
}
