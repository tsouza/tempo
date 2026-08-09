package vparquet4

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/grafana/tempo/pkg/traceql"
)

// TestNewSpanDrivesStructuralOperators pins the property the constructor
// exists for: a span built from plain data is accepted by the structural
// operators, which type-assert their arguments back to *span.
func TestNewSpanDrivesStructuralOperators(t *testing.T) {
	// A three-span tree: root(1..6) -> child(2..5) -> grandchild(3..4).
	root := NewSpan(SpanData{NestedSetLeft: 1, NestedSetRight: 6})
	child := NewSpan(SpanData{NestedSetParent: 1, NestedSetLeft: 2, NestedSetRight: 5})
	grandchild := NewSpan(SpanData{NestedSetParent: 2, NestedSetLeft: 3, NestedSetRight: 4})

	// {child} >> {} : the descendants of child, i.e. the grandchild only.
	got := root.DescendantOf(
		[]traceql.Span{child},
		[]traceql.Span{root, child, grandchild},
		false, false, false, nil,
	)
	require.Equal(t, []traceql.Span{grandchild}, got)

	// {child} > {} : the direct children of child, also the grandchild.
	got = root.ChildOf(
		[]traceql.Span{child},
		[]traceql.Span{root, child, grandchild},
		false, false, false, nil,
	)
	require.Equal(t, []traceql.Span{grandchild}, got)
}

// TestNewSpanSiblingOf covers the one operator that reads nestedSetParent
// alone, and the identity rule that a span is not its own sibling.
func TestNewSpanSiblingOf(t *testing.T) {
	left := NewSpan(SpanData{NestedSetParent: 1, NestedSetLeft: 2, NestedSetRight: 3})
	right := NewSpan(SpanData{NestedSetParent: 1, NestedSetLeft: 4, NestedSetRight: 5})
	orphan := NewSpan(SpanData{NestedSetParent: 9, NestedSetLeft: 6, NestedSetRight: 7})

	all := []traceql.Span{left, right, orphan}
	got := left.SiblingOf(all, all, false, true, nil)
	require.ElementsMatch(t, []traceql.Span{left, right}, got)
}

// TestNewSpanCarriesDataAndAttributes pins that the plain-data fields and
// every attribute scope survive construction.
func TestNewSpanCarriesDataAndAttributes(t *testing.T) {
	name := traceql.NewAttribute("service.name")
	s := NewSpan(SpanData{
		ID:                 []byte{1, 2, 3, 4, 5, 6, 7, 8},
		StartTimeUnixNanos: 1000,
		DurationNanos:      250,
		SpanAttrs: []SpanAttr{
			{Attr: traceql.IntrinsicNameAttribute, Value: traceql.NewStaticString("GET /")},
		},
		ResourceAttrs: []SpanAttr{
			{Attr: name, Value: traceql.NewStaticString("frontend")},
		},
	})

	require.Equal(t, []byte{1, 2, 3, 4, 5, 6, 7, 8}, s.ID())
	require.Equal(t, uint64(1000), s.StartTimeUnixNanos())
	require.Equal(t, uint64(250), s.DurationNanos())

	got, ok := s.AttributeFor(traceql.IntrinsicNameAttribute)
	require.True(t, ok)
	require.Equal(t, traceql.NewStaticString("GET /"), got)

	got, ok = s.AttributeFor(name)
	require.True(t, ok)
	require.Equal(t, traceql.NewStaticString("frontend"), got)

	require.Len(t, s.AllAttributes(), 2)
}
