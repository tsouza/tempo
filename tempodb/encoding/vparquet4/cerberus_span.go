package vparquet4

import "github.com/grafana/tempo/pkg/traceql"

// This file exposes a data-only constructor for this package's
// traceql.Span implementation. Added for github.com/tsouza/cerberus.
//
// # Why a constructor is needed
//
// traceql.Span is an interface, but three of its methods — DescendantOf,
// ChildOf and SiblingOf — are implemented here by type-asserting every
// element back to *span in order to read nestedSetLeft/Right/Parent. A
// caller that supplies its own traceql.Span implementation therefore
// cannot use the structural operators at all; it would have to
// reimplement them, which is precisely what a differential test must not
// do.
//
// The structural methods themselves touch nothing but the three
// nested-set integers — no parquet page, no row number, no block. So a
// *span built from plain data behaves identically to one decoded from a
// parquet file for every purpose the query engine has. Upstream's own
// tests already rely on this (see TestDescendantOf, which builds spans as
// bare &span{nestedSetLeft: …, nestedSetRight: …} literals); this file
// only makes the same construction reachable from outside the package.
//
// Nothing here changes any behaviour. It is an exported spelling of a
// struct literal.

// SpanAttr pairs one TraceQL attribute with the value a span carries for
// it. It is the exported form of this package's unexported attrVal.
type SpanAttr struct {
	Attr  traceql.Attribute
	Value traceql.Static
}

// SpanData is a plain-data description of one span, carrying exactly the
// fields the query engine reads: identity, timing, the nested-set
// numbering the structural operators walk, and the six attribute scopes.
//
// The storage-coupled fields of the underlying span (the parquet row
// number and the callback-spanset bookkeeping) are deliberately absent:
// no engine path reads them, and exposing them would tie a caller to the
// block format.
//
// The nested-set numbering is the caller's to supply. Upstream computes
// it when a block is written; a caller building spans from another source
// numbers the parent/child tree itself. Note that the engine treats 0 as
// "missing data, never a match" for all three fields, so a real numbering
// starts at 1.
type SpanData struct {
	// ID is the span ID, as raw bytes.
	ID []byte

	// StartTimeUnixNanos and DurationNanos back the intrinsics of the
	// same name.
	StartTimeUnixNanos uint64
	DurationNanos      uint64

	// NestedSetParent is the nestedSetLeft of this span's parent, or 0
	// for a root span. NestedSetLeft and NestedSetRight are the span's
	// own pre/post-order numbers.
	NestedSetParent int32
	NestedSetLeft   int32
	NestedSetRight  int32

	// The six attribute scopes, in the same shape the decoder builds.
	// Order within a scope is preserved; AttributeFor resolves an
	// unscoped attribute by searching the scopes in upstream's own
	// precedence order regardless of how these were supplied.
	SpanAttrs            []SpanAttr
	ResourceAttrs        []SpanAttr
	TraceAttrs           []SpanAttr
	EventAttrs           []SpanAttr
	LinkAttrs            []SpanAttr
	InstrumentationAttrs []SpanAttr
}

// NewSpan builds this package's traceql.Span implementation from plain
// data, so callers outside the package can drive the query engine —
// including the structural operators — over spans that did not come from
// a parquet block.
//
// The returned span is NOT drawn from this package's pool, so its
// Release method returns a span to that pool which was never taken from
// it. That is harmless (the pool is a free list, not a registry) but is
// the reason this constructor is documented as suiting test and
// differential-oracle callers rather than the read path.
func NewSpan(d SpanData) traceql.Span {
	return &span{
		id:                   d.ID,
		startTimeUnixNanos:   d.StartTimeUnixNanos,
		durationNanos:        d.DurationNanos,
		nestedSetParent:      d.NestedSetParent,
		nestedSetLeft:        d.NestedSetLeft,
		nestedSetRight:       d.NestedSetRight,
		spanAttrs:            toAttrVals(d.SpanAttrs),
		resourceAttrs:        toAttrVals(d.ResourceAttrs),
		traceAttrs:           toAttrVals(d.TraceAttrs),
		eventAttrs:           toAttrVals(d.EventAttrs),
		linkAttrs:            toAttrVals(d.LinkAttrs),
		instrumentationAttrs: toAttrVals(d.InstrumentationAttrs),
	}
}

func toAttrVals(in []SpanAttr) []attrVal {
	if len(in) == 0 {
		return nil
	}
	out := make([]attrVal, 0, len(in))
	for _, a := range in {
		out = append(out, attrVal{a: a.Attr, s: a.Value})
	}
	return out
}
