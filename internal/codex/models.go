package codex

import "os"

type Models struct{ Assess, Implement string }

func Defaults() Models {
	m := Models{"gpt-6-luna", "gpt-6.2-sol"}
	if v := os.Getenv("SMITH_MODEL"); v != "" {
		m = Models{v, v}
	}
	if v := os.Getenv("SMITH_ASSESS_MODEL"); v != "" {
		m.Assess = v
	}
	if v := os.Getenv("SMITH_IMPLEMENT_MODEL"); v != "" {
		m.Implement = v
	}
	return m
}
