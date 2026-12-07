package diamond

type Request struct {
	JobID  string   `json:"jobId"`
	Tool   string   `json:"tool"`
	Params []string `json:"params"`
}
