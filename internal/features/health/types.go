package health

type Status struct {
	Status      string `json:"status"`
	Environment string `json:"env"`
	Version     string `json:"version"`
}
