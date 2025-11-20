package optimizer

import "github.com/GlobalAA/tinify/internal/config"

type Optimizer struct {
	Config              *config.Config
	AvailableExtensions []string
}

type createdResponse struct {
	Output struct {
		Url string `json:"url"`
	} `json:"output"`
}
