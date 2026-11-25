package agentquery

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSchemaGuideProgressiveDiscovery(t *testing.T) {
	type item struct{ ID string }
	s := NewSchema[item]()
	s.Field("id", func(x item) any { return x.ID })
	s.Guide("release", GuideTopic{
		Purpose:   "Coordinate release trains and approval gates.",
		WhenToUse: "When staging or shipping a version.",
		Rules:     []string{"Approve all child release gates before canary."},
		Workflows: []GuideWorkflow{{Name: "ship", Trigger: "Ready to release", Steps: []string{"move(GATE, approved)", "move(TRAIN, rolled_out)"}}},
	})

	// 1. schema() includes lightweight guides TOC without dumping full steps
	rawSchema, err := s.QueryJSON(`schema()`)
	if err != nil {
		t.Fatalf("schema(): %v", err)
	}
	var sch map[string]any
	if err := json.Unmarshal(rawSchema, &sch); err != nil {
		t.Fatal(err)
	}
	guidesTOC, ok := sch["guides"].(map[string]any)
	if !ok {
		t.Fatalf("expected guides TOC in schema(), got %s", string(rawSchema))
	}
	topics, _ := guidesTOC["topics"].([]any)
	if len(topics) != 1 {
		t.Fatalf("expected 1 TOC topic, got %+v", guidesTOC)
	}

	// 2. guide(topic="release") fetches the full topic playbook
	rawGuide, err := s.QueryJSON(`guide(topic="release")`)
	if err != nil {
		t.Fatalf("guide(topic=release): %v", err)
	}
	if !strings.Contains(string(rawGuide), "Approve all child release gates") {
		t.Fatalf("unexpected guide output: %s", string(rawGuide))
	}

	// 3. RenderGuideMarkdown produces concise English Markdown
	md := RenderGuideMarkdown("Project Guide", "Cross-dim lifecycle.", []GuideTopic{{
		Topic: "release", Purpose: "Coordinate release trains.", Rules: []string{"Gate first."},
	}})
	if !strings.Contains(md, "# Project Guide") || !strings.Contains(md, "## release") || !strings.Contains(md, "Gate first.") {
		t.Fatalf("unexpected markdown:\n%s", md)
	}
}
