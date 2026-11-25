package agentquery

import (
	"slices"
	"testing"
)

func TestParsePredicateAndQualifiedPaths(t *testing.T) {
	lim := DefaultQueryLimits()

	expr, err := ParsePredicate(`equals(status, "done")`, lim)
	if err != nil {
		t.Fatalf("ParsePredicate: %v", err)
	}
	if expr.Kind != ExpressionPredicate || expr.Predicate.Field != "status" {
		t.Fatalf("unexpected AST: %+v", expr)
	}

	qexpr, err := ParseQualifiedPredicate(`satisfiesAll(equals(taskboard.state, "done"), not(isMissing(knowledge.props.owner)))`, lim)
	if err != nil {
		t.Fatalf("ParseQualifiedPredicate: %v", err)
	}
	if qexpr.Kind != ExpressionSatisfiesAll || len(qexpr.Children) != 2 {
		t.Fatalf("unexpected qualified AST: %+v", qexpr)
	}
	if qexpr.Children[0].Predicate.Field != "taskboard__state" {
		t.Fatalf("expected taskboard__state, got %q", qexpr.Children[0].Predicate.Field)
	}
	if qexpr.Children[1].Child.Predicate.Field != "knowledge__props__owner" {
		t.Fatalf("expected knowledge__props__owner, got %q", qexpr.Children[1].Child.Predicate.Field)
	}
	// Trailing garbage must be rejected.
	if _, err := ParsePredicate(`equals(status, "done") trailing`, lim); err == nil {
		t.Fatal("expected syntax error for trailing tokens")
	}
}

func TestParseDSLCall(t *testing.T) {
	lim := DefaultQueryLimits()

	call, err := ParseDSLCall(`views.project(dims="taskboard,feedback") where equals(taskboard.state, "done") sortOrder(taskboard.state ascending) take 10 { id title }`, lim)
	if err != nil {
		t.Fatalf("ParseDSLCall query: %v", err)
	}
	if call.Operation != "views.project" || call.NamedArgs["dims"] != "taskboard,feedback" {
		t.Fatalf("unexpected call header: %+v", call)
	}
	if call.WhereCanonical != `equals(taskboard__state, "done")` {
		t.Fatalf("unexpected where canonical: %q", call.WhereCanonical)
	}
	if call.Take == nil || *call.Take != 10 || len(call.Fields) != 2 {
		t.Fatalf("unexpected take/fields: %+v", call)
	}

	mcall, err := ParseDSLCall(`move(TASK-261125-ok1x93, done, reason="SPEC-04 shipped")`, lim)
	if err != nil {
		t.Fatalf("ParseDSLCall mutation: %v", err)
	}
	if mcall.Operation != "move" || len(mcall.PositionalArgs) != 2 || mcall.PositionalArgs[0] != "TASK-261125-ok1x93" || mcall.PositionalArgs[1] != "done" || mcall.NamedArgs["reason"] != "SPEC-04 shipped" {
		t.Fatalf("unexpected mutation call: %+v", mcall)
	}
}

func TestMutationErrorAllowedValues(t *testing.T) {
	errs := validateMutationArgs(
		map[string]string{"state": "in-progress"},
		[]Arg{{Key: "state", Value: "in-progress"}},
		[]ParameterDef{{Name: "state", Type: "string", Required: true, Enum: []string{"in_progress", "accepted", "dropped"}}},
	)
	if len(errs) != 1 {
		t.Fatalf("expected 1 error, got %+v", errs)
	}
	if errs[0].Code != ErrInvalidValue || !slices.Equal(errs[0].AllowedValues, []string{"in_progress", "accepted", "dropped"}) || errs[0].Hint == "" {
		t.Fatalf("expected allowed_values and hint, got %+v", errs[0])
	}
}
