package rules

type Danger string

const (
	DangerLow    Danger = "LOW"
	DangerMedium Danger = "MEDIUM"
	DangerHigh   Danger = "HIGH"
)

type Finding struct {
	Severity       Danger
	Path           string
	Message        string
	Recommendation string
}

type Rule interface {
	Keys() []string
	Evaluate(path string, key string, value interface{}) []Finding
}

type Registry struct {
	index map[string][]Rule
}

var Global = &Registry{index: make(map[string][]Rule)}

func Register(r Rule) {
	for _, k := range r.Keys() {
		Global.index[k] = append(Global.index[k], r)
	}
}

func (reg *Registry) Match(key string) []Rule {
	return reg.index[key]
}
