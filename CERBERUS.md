# Cerberus fork notes

This branch (`cerberus-accessors`) adds narrow accessors needed by
[github.com/tsouza/cerberus](https://github.com/tsouza/cerberus).

Each commit is one accessor or one rename so the patches can be
upstreamed individually if Grafana wants them.

Beyond `pkg/traceql`, the branch exports `vparquet4.NewSpan` — a
data-only constructor for the package's `traceql.Span` implementation.
The structural operators (`>>`, `>`, `~`) are methods on that concrete
type and type-assert their arguments back to it, so an external caller
cannot exercise them through a `traceql.Span` of its own. Cerberus uses
the constructor to run upstream's real structural semantics as a
differential oracle over spans read from ClickHouse.

Upstream: <https://github.com/grafana/tempo> (AGPL-3.0).
LICENSE is unchanged.
