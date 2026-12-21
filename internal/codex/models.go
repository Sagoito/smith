package codex

import "os"

type Models struct{ Assess, Implement, Review string }

func Defaults() Models {
	m := Models{Assess: "gpt-6-luna", Implement: "gpt-6.2-sol"}
	if v := os.Getenv("SMITH_MODEL"); v != "" {
		m.Assess, m.Implement = v, v
	}
	if v := os.Getenv("SMITH_ASSESS_MODEL"); v != "" {
		m.Assess = v
	}
	if v := os.Getenv("SMITH_IMPLEMENT_MODEL"); v != "" {
		m.Implement = v
	}
	m.Review = m.Implement
	if v := os.Getenv("SMITH_REVIEW_MODEL"); v != "" {
		m.Review = v
	}
	return m
}
