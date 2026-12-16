// Code generated DO NOT EDIT

package cmds

import "strconv"

type FtAggregate Incomplete

func (b Builder) FtAggregate() (c FtAggregate) {
	c = FtAggregate{cs: get(), ks: b.ks, cf: int16(readonly)}
	c.cs.s = append(c.cs.s, "FT.AGGREGATE")
	return c
}

func (c FtAggregate) Index(index string) FtAggregateIndex {
	c.cs.s = append(c.cs.s, index)
	return (FtAggregateIndex)(c)
}

type FtAggregateAddscores Incomplete

func (c FtAggregateAddscores) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateAddscores) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateCursorCount Incomplete

func (c FtAggregateCursorCount) Maxidle(idleTime int64) FtAggregateCursorMaxidle {
	c.cs.s = append(c.cs.s, "MAXIDLE", strconv.FormatInt(idleTime, 10))
	return (FtAggregateCursorMaxidle)(c)
}

func (c FtAggregateCursorCount) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateCursorCount) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateCursorCount) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateCursorCount) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateCursorMaxidle Incomplete

func (c FtAggregateCursorMaxidle) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateCursorMaxidle) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateCursorMaxidle) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateCursorMaxidle) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateCursorWithcursor Incomplete

func (c FtAggregateCursorWithcursor) Count(readSize int64) FtAggregateCursorCount {
	c.cs.s = append(c.cs.s, "COUNT", strconv.FormatInt(readSize, 10))
	return (FtAggregateCursorCount)(c)
}

func (c FtAggregateCursorWithcursor) Maxidle(idleTime int64) FtAggregateCursorMaxidle {
	c.cs.s = append(c.cs.s, "MAXIDLE", strconv.FormatInt(idleTime, 10))
	return (FtAggregateCursorMaxidle)(c)
}

func (c FtAggregateCursorWithcursor) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateCursorWithcursor) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateCursorWithcursor) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateCursorWithcursor) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateDialect Incomplete

func (c FtAggregateDialect) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateIndex Incomplete

func (c FtAggregateIndex) Query(query string) FtAggregateQuery {
	c.cs.s = append(c.cs.s, query)
	return (FtAggregateQuery)(c)
}

type FtAggregateInorder Incomplete

func (c FtAggregateInorder) Slop(slop int64) FtAggregateSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtAggregateSlop)(c)
}

func (c FtAggregateInorder) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateInorder) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateInorder) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateInorder) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateInorder) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateInorder) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateInorder) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateInorder) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateInorder) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateInorder) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateInorder) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateInorder) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpApplyApply Incomplete

func (c FtAggregateOpApplyApply) As(name string) FtAggregateOpApplyAs {
	c.cs.s = append(c.cs.s, "AS", name)
	return (FtAggregateOpApplyAs)(c)
}

type FtAggregateOpApplyAs Incomplete

func (c FtAggregateOpApplyAs) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpApplyAs) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateOpApplyAs) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateOpApplyAs) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpApplyAs) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateOpApplyAs) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateOpApplyAs) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpApplyAs) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpApplyAs) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpApplyAs) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpApplyAs) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpApplyAs) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpFilter Incomplete

func (c FtAggregateOpFilter) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateOpFilter) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpFilter) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpFilter) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateOpFilter) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateOpFilter) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpFilter) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return c
}

func (c FtAggregateOpFilter) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpFilter) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpFilter) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpFilter) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpFilter) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpGroupbyGroupby Incomplete

func (c FtAggregateOpGroupbyGroupby) Property(property ...string) FtAggregateOpGroupbyProperty {
	c.cs.s = append(c.cs.s, property...)
	return (FtAggregateOpGroupbyProperty)(c)
}

func (c FtAggregateOpGroupbyGroupby) Reduce(function string) FtAggregateOpGroupbyReduceReduce {
	c.cs.s = append(c.cs.s, "REDUCE", function)
	return (FtAggregateOpGroupbyReduceReduce)(c)
}

func (c FtAggregateOpGroupbyGroupby) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return c
}

func (c FtAggregateOpGroupbyGroupby) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateOpGroupbyGroupby) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpGroupbyGroupby) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateOpGroupbyGroupby) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateOpGroupbyGroupby) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpGroupbyGroupby) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpGroupbyGroupby) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpGroupbyGroupby) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpGroupbyGroupby) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpGroupbyGroupby) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpGroupbyGroupby) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpGroupbyProperty Incomplete

func (c FtAggregateOpGroupbyProperty) Property(property ...string) FtAggregateOpGroupbyProperty {
	c.cs.s = append(c.cs.s, property...)
	return c
}

func (c FtAggregateOpGroupbyProperty) Reduce(function string) FtAggregateOpGroupbyReduceReduce {
	c.cs.s = append(c.cs.s, "REDUCE", function)
	return (FtAggregateOpGroupbyReduceReduce)(c)
}

func (c FtAggregateOpGroupbyProperty) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateOpGroupbyProperty) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateOpGroupbyProperty) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpGroupbyProperty) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateOpGroupbyProperty) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateOpGroupbyProperty) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpGroupbyProperty) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpGroupbyProperty) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpGroupbyProperty) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpGroupbyProperty) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpGroupbyProperty) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpGroupbyProperty) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpGroupbyReduceArg Incomplete

func (c FtAggregateOpGroupbyReduceArg) Arg(arg ...string) FtAggregateOpGroupbyReduceArg {
	c.cs.s = append(c.cs.s, arg...)
	return c
}

func (c FtAggregateOpGroupbyReduceArg) As(name string) FtAggregateOpGroupbyReduceAs {
	c.cs.s = append(c.cs.s, "AS", name)
	return (FtAggregateOpGroupbyReduceAs)(c)
}

func (c FtAggregateOpGroupbyReduceArg) By(by string) FtAggregateOpGroupbyReduceBy {
	c.cs.s = append(c.cs.s, "BY", by)
	return (FtAggregateOpGroupbyReduceBy)(c)
}

func (c FtAggregateOpGroupbyReduceArg) Asc() FtAggregateOpGroupbyReduceOrderAsc {
	c.cs.s = append(c.cs.s, "ASC")
	return (FtAggregateOpGroupbyReduceOrderAsc)(c)
}

func (c FtAggregateOpGroupbyReduceArg) Desc() FtAggregateOpGroupbyReduceOrderDesc {
	c.cs.s = append(c.cs.s, "DESC")
	return (FtAggregateOpGroupbyReduceOrderDesc)(c)
}

func (c FtAggregateOpGroupbyReduceArg) Reduce(function string) FtAggregateOpGroupbyReduceReduce {
	c.cs.s = append(c.cs.s, "REDUCE", function)
	return (FtAggregateOpGroupbyReduceReduce)(c)
}

func (c FtAggregateOpGroupbyReduceArg) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateOpGroupbyReduceArg) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateOpGroupbyReduceArg) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpGroupbyReduceArg) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateOpGroupbyReduceArg) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateOpGroupbyReduceArg) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpGroupbyReduceArg) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpGroupbyReduceArg) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpGroupbyReduceArg) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpGroupbyReduceArg) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpGroupbyReduceArg) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpGroupbyReduceArg) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpGroupbyReduceAs Incomplete

func (c FtAggregateOpGroupbyReduceAs) By(by string) FtAggregateOpGroupbyReduceBy {
	c.cs.s = append(c.cs.s, "BY", by)
	return (FtAggregateOpGroupbyReduceBy)(c)
}

func (c FtAggregateOpGroupbyReduceAs) Asc() FtAggregateOpGroupbyReduceOrderAsc {
	c.cs.s = append(c.cs.s, "ASC")
	return (FtAggregateOpGroupbyReduceOrderAsc)(c)
}

func (c FtAggregateOpGroupbyReduceAs) Desc() FtAggregateOpGroupbyReduceOrderDesc {
	c.cs.s = append(c.cs.s, "DESC")
	return (FtAggregateOpGroupbyReduceOrderDesc)(c)
}

func (c FtAggregateOpGroupbyReduceAs) Reduce(function string) FtAggregateOpGroupbyReduceReduce {
	c.cs.s = append(c.cs.s, "REDUCE", function)
	return (FtAggregateOpGroupbyReduceReduce)(c)
}

func (c FtAggregateOpGroupbyReduceAs) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateOpGroupbyReduceAs) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateOpGroupbyReduceAs) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpGroupbyReduceAs) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateOpGroupbyReduceAs) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateOpGroupbyReduceAs) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpGroupbyReduceAs) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpGroupbyReduceAs) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpGroupbyReduceAs) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpGroupbyReduceAs) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpGroupbyReduceAs) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpGroupbyReduceAs) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpGroupbyReduceBy Incomplete

func (c FtAggregateOpGroupbyReduceBy) Asc() FtAggregateOpGroupbyReduceOrderAsc {
	c.cs.s = append(c.cs.s, "ASC")
	return (FtAggregateOpGroupbyReduceOrderAsc)(c)
}

func (c FtAggregateOpGroupbyReduceBy) Desc() FtAggregateOpGroupbyReduceOrderDesc {
	c.cs.s = append(c.cs.s, "DESC")
	return (FtAggregateOpGroupbyReduceOrderDesc)(c)
}

func (c FtAggregateOpGroupbyReduceBy) Reduce(function string) FtAggregateOpGroupbyReduceReduce {
	c.cs.s = append(c.cs.s, "REDUCE", function)
	return (FtAggregateOpGroupbyReduceReduce)(c)
}

func (c FtAggregateOpGroupbyReduceBy) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateOpGroupbyReduceBy) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateOpGroupbyReduceBy) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpGroupbyReduceBy) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateOpGroupbyReduceBy) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateOpGroupbyReduceBy) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpGroupbyReduceBy) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpGroupbyReduceBy) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpGroupbyReduceBy) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpGroupbyReduceBy) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpGroupbyReduceBy) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpGroupbyReduceBy) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpGroupbyReduceNargs Incomplete

func (c FtAggregateOpGroupbyReduceNargs) Arg(arg ...string) FtAggregateOpGroupbyReduceArg {
	c.cs.s = append(c.cs.s, arg...)
	return (FtAggregateOpGroupbyReduceArg)(c)
}

func (c FtAggregateOpGroupbyReduceNargs) As(name string) FtAggregateOpGroupbyReduceAs {
	c.cs.s = append(c.cs.s, "AS", name)
	return (FtAggregateOpGroupbyReduceAs)(c)
}

func (c FtAggregateOpGroupbyReduceNargs) By(by string) FtAggregateOpGroupbyReduceBy {
	c.cs.s = append(c.cs.s, "BY", by)
	return (FtAggregateOpGroupbyReduceBy)(c)
}

func (c FtAggregateOpGroupbyReduceNargs) Asc() FtAggregateOpGroupbyReduceOrderAsc {
	c.cs.s = append(c.cs.s, "ASC")
	return (FtAggregateOpGroupbyReduceOrderAsc)(c)
}

func (c FtAggregateOpGroupbyReduceNargs) Desc() FtAggregateOpGroupbyReduceOrderDesc {
	c.cs.s = append(c.cs.s, "DESC")
	return (FtAggregateOpGroupbyReduceOrderDesc)(c)
}

func (c FtAggregateOpGroupbyReduceNargs) Reduce(function string) FtAggregateOpGroupbyReduceReduce {
	c.cs.s = append(c.cs.s, "REDUCE", function)
	return (FtAggregateOpGroupbyReduceReduce)(c)
}

func (c FtAggregateOpGroupbyReduceNargs) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateOpGroupbyReduceNargs) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateOpGroupbyReduceNargs) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpGroupbyReduceNargs) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateOpGroupbyReduceNargs) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateOpGroupbyReduceNargs) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpGroupbyReduceNargs) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpGroupbyReduceNargs) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpGroupbyReduceNargs) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpGroupbyReduceNargs) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpGroupbyReduceNargs) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpGroupbyReduceNargs) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpGroupbyReduceOrderAsc Incomplete

func (c FtAggregateOpGroupbyReduceOrderAsc) Reduce(function string) FtAggregateOpGroupbyReduceReduce {
	c.cs.s = append(c.cs.s, "REDUCE", function)
	return (FtAggregateOpGroupbyReduceReduce)(c)
}

func (c FtAggregateOpGroupbyReduceOrderAsc) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateOpGroupbyReduceOrderAsc) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateOpGroupbyReduceOrderAsc) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpGroupbyReduceOrderAsc) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateOpGroupbyReduceOrderAsc) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateOpGroupbyReduceOrderAsc) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpGroupbyReduceOrderAsc) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpGroupbyReduceOrderAsc) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpGroupbyReduceOrderAsc) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpGroupbyReduceOrderAsc) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpGroupbyReduceOrderAsc) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpGroupbyReduceOrderAsc) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpGroupbyReduceOrderDesc Incomplete

func (c FtAggregateOpGroupbyReduceOrderDesc) Reduce(function string) FtAggregateOpGroupbyReduceReduce {
	c.cs.s = append(c.cs.s, "REDUCE", function)
	return (FtAggregateOpGroupbyReduceReduce)(c)
}

func (c FtAggregateOpGroupbyReduceOrderDesc) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateOpGroupbyReduceOrderDesc) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateOpGroupbyReduceOrderDesc) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpGroupbyReduceOrderDesc) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateOpGroupbyReduceOrderDesc) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateOpGroupbyReduceOrderDesc) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpGroupbyReduceOrderDesc) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpGroupbyReduceOrderDesc) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpGroupbyReduceOrderDesc) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpGroupbyReduceOrderDesc) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpGroupbyReduceOrderDesc) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpGroupbyReduceOrderDesc) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpGroupbyReduceReduce Incomplete

func (c FtAggregateOpGroupbyReduceReduce) Nargs(nargs int64) FtAggregateOpGroupbyReduceNargs {
	c.cs.s = append(c.cs.s, strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyReduceNargs)(c)
}

type FtAggregateOpLimitLimit Incomplete

func (c FtAggregateOpLimitLimit) OffsetNum(offset int64, num int64) FtAggregateOpLimitOffsetNum {
	c.cs.s = append(c.cs.s, strconv.FormatInt(offset, 10), strconv.FormatInt(num, 10))
	return (FtAggregateOpLimitOffsetNum)(c)
}

type FtAggregateOpLimitOffsetNum Incomplete

func (c FtAggregateOpLimitOffsetNum) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateOpLimitOffsetNum) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateOpLimitOffsetNum) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpLimitOffsetNum) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpLimitOffsetNum) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateOpLimitOffsetNum) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateOpLimitOffsetNum) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpLimitOffsetNum) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpLimitOffsetNum) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpLimitOffsetNum) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpLimitOffsetNum) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpLimitOffsetNum) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpLoadAs Incomplete

func (c FtAggregateOpLoadAs) Field(field ...string) FtAggregateOpLoadField {
	c.cs.s = append(c.cs.s, field...)
	return (FtAggregateOpLoadField)(c)
}

func (c FtAggregateOpLoadAs) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpLoadAs) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateOpLoadAs) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateOpLoadAs) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpLoadAs) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateOpLoadAs) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateOpLoadAs) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpLoadAs) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpLoadAs) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpLoadAs) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpLoadAs) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpLoadAs) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpLoadField Incomplete

func (c FtAggregateOpLoadField) Field(field ...string) FtAggregateOpLoadField {
	c.cs.s = append(c.cs.s, field...)
	return c
}

func (c FtAggregateOpLoadField) As(alias string) FtAggregateOpLoadAs {
	c.cs.s = append(c.cs.s, "AS", alias)
	return (FtAggregateOpLoadAs)(c)
}

func (c FtAggregateOpLoadField) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpLoadField) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateOpLoadField) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateOpLoadField) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpLoadField) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateOpLoadField) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateOpLoadField) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpLoadField) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpLoadField) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpLoadField) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpLoadField) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpLoadField) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpLoadLoad Incomplete

func (c FtAggregateOpLoadLoad) Field(field ...string) FtAggregateOpLoadField {
	c.cs.s = append(c.cs.s, field...)
	return (FtAggregateOpLoadField)(c)
}

type FtAggregateOpLoadallLoadAll Incomplete

func (c FtAggregateOpLoadallLoadAll) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpLoadallLoadAll) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpLoadallLoadAll) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateOpLoadallLoadAll) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateOpLoadallLoadAll) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpLoadallLoadAll) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateOpLoadallLoadAll) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return c
}

func (c FtAggregateOpLoadallLoadAll) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpLoadallLoadAll) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpLoadallLoadAll) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpLoadallLoadAll) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpLoadallLoadAll) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpSortbyFieldsOrderAsc Incomplete

func (c FtAggregateOpSortbyFieldsOrderAsc) Property(property string) FtAggregateOpSortbyFieldsProperty {
	c.cs.s = append(c.cs.s, property)
	return (FtAggregateOpSortbyFieldsProperty)(c)
}

func (c FtAggregateOpSortbyFieldsOrderAsc) Max(num int64) FtAggregateOpSortbyMax {
	c.cs.s = append(c.cs.s, "MAX", strconv.FormatInt(num, 10))
	return (FtAggregateOpSortbyMax)(c)
}

func (c FtAggregateOpSortbyFieldsOrderAsc) Withcount() FtAggregateOpSortbyWithcount {
	c.cs.s = append(c.cs.s, "WITHCOUNT")
	return (FtAggregateOpSortbyWithcount)(c)
}

func (c FtAggregateOpSortbyFieldsOrderAsc) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpSortbyFieldsOrderAsc) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateOpSortbyFieldsOrderAsc) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateOpSortbyFieldsOrderAsc) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpSortbyFieldsOrderAsc) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpSortbyFieldsOrderAsc) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateOpSortbyFieldsOrderAsc) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateOpSortbyFieldsOrderAsc) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpSortbyFieldsOrderAsc) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpSortbyFieldsOrderAsc) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpSortbyFieldsOrderAsc) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpSortbyFieldsOrderAsc) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpSortbyFieldsOrderDesc Incomplete

func (c FtAggregateOpSortbyFieldsOrderDesc) Property(property string) FtAggregateOpSortbyFieldsProperty {
	c.cs.s = append(c.cs.s, property)
	return (FtAggregateOpSortbyFieldsProperty)(c)
}

func (c FtAggregateOpSortbyFieldsOrderDesc) Max(num int64) FtAggregateOpSortbyMax {
	c.cs.s = append(c.cs.s, "MAX", strconv.FormatInt(num, 10))
	return (FtAggregateOpSortbyMax)(c)
}

func (c FtAggregateOpSortbyFieldsOrderDesc) Withcount() FtAggregateOpSortbyWithcount {
	c.cs.s = append(c.cs.s, "WITHCOUNT")
	return (FtAggregateOpSortbyWithcount)(c)
}

func (c FtAggregateOpSortbyFieldsOrderDesc) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpSortbyFieldsOrderDesc) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateOpSortbyFieldsOrderDesc) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateOpSortbyFieldsOrderDesc) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpSortbyFieldsOrderDesc) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpSortbyFieldsOrderDesc) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateOpSortbyFieldsOrderDesc) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateOpSortbyFieldsOrderDesc) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpSortbyFieldsOrderDesc) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpSortbyFieldsOrderDesc) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpSortbyFieldsOrderDesc) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpSortbyFieldsOrderDesc) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpSortbyFieldsProperty Incomplete

func (c FtAggregateOpSortbyFieldsProperty) Asc() FtAggregateOpSortbyFieldsOrderAsc {
	c.cs.s = append(c.cs.s, "ASC")
	return (FtAggregateOpSortbyFieldsOrderAsc)(c)
}

func (c FtAggregateOpSortbyFieldsProperty) Desc() FtAggregateOpSortbyFieldsOrderDesc {
	c.cs.s = append(c.cs.s, "DESC")
	return (FtAggregateOpSortbyFieldsOrderDesc)(c)
}

func (c FtAggregateOpSortbyFieldsProperty) Property(property string) FtAggregateOpSortbyFieldsProperty {
	c.cs.s = append(c.cs.s, property)
	return c
}

func (c FtAggregateOpSortbyFieldsProperty) Max(num int64) FtAggregateOpSortbyMax {
	c.cs.s = append(c.cs.s, "MAX", strconv.FormatInt(num, 10))
	return (FtAggregateOpSortbyMax)(c)
}

func (c FtAggregateOpSortbyFieldsProperty) Withcount() FtAggregateOpSortbyWithcount {
	c.cs.s = append(c.cs.s, "WITHCOUNT")
	return (FtAggregateOpSortbyWithcount)(c)
}

func (c FtAggregateOpSortbyFieldsProperty) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpSortbyFieldsProperty) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateOpSortbyFieldsProperty) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateOpSortbyFieldsProperty) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpSortbyFieldsProperty) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpSortbyFieldsProperty) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateOpSortbyFieldsProperty) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateOpSortbyFieldsProperty) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpSortbyFieldsProperty) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpSortbyFieldsProperty) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpSortbyFieldsProperty) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpSortbyFieldsProperty) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpSortbyMax Incomplete

func (c FtAggregateOpSortbyMax) Withcount() FtAggregateOpSortbyWithcount {
	c.cs.s = append(c.cs.s, "WITHCOUNT")
	return (FtAggregateOpSortbyWithcount)(c)
}

func (c FtAggregateOpSortbyMax) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpSortbyMax) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateOpSortbyMax) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateOpSortbyMax) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpSortbyMax) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpSortbyMax) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateOpSortbyMax) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateOpSortbyMax) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpSortbyMax) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpSortbyMax) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpSortbyMax) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpSortbyMax) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpSortbySortby Incomplete

func (c FtAggregateOpSortbySortby) Property(property string) FtAggregateOpSortbyFieldsProperty {
	c.cs.s = append(c.cs.s, property)
	return (FtAggregateOpSortbyFieldsProperty)(c)
}

func (c FtAggregateOpSortbySortby) Max(num int64) FtAggregateOpSortbyMax {
	c.cs.s = append(c.cs.s, "MAX", strconv.FormatInt(num, 10))
	return (FtAggregateOpSortbyMax)(c)
}

func (c FtAggregateOpSortbySortby) Withcount() FtAggregateOpSortbyWithcount {
	c.cs.s = append(c.cs.s, "WITHCOUNT")
	return (FtAggregateOpSortbyWithcount)(c)
}

func (c FtAggregateOpSortbySortby) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpSortbySortby) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateOpSortbySortby) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateOpSortbySortby) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpSortbySortby) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpSortbySortby) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateOpSortbySortby) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return c
}

func (c FtAggregateOpSortbySortby) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpSortbySortby) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpSortbySortby) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpSortbySortby) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpSortbySortby) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateOpSortbyWithcount Incomplete

func (c FtAggregateOpSortbyWithcount) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateOpSortbyWithcount) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateOpSortbyWithcount) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateOpSortbyWithcount) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateOpSortbyWithcount) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateOpSortbyWithcount) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateOpSortbyWithcount) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateOpSortbyWithcount) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateOpSortbyWithcount) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateOpSortbyWithcount) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateOpSortbyWithcount) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateOpSortbyWithcount) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateParamsNameValue Incomplete

func (c FtAggregateParamsNameValue) NameValue(name string, value string) FtAggregateParamsNameValue {
	c.cs.s = append(c.cs.s, name, value)
	return c
}

func (c FtAggregateParamsNameValue) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateParamsNameValue) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateParamsNameValue) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateParamsNargs Incomplete

func (c FtAggregateParamsNargs) NameValue() FtAggregateParamsNameValue {
	return (FtAggregateParamsNameValue)(c)
}

type FtAggregateParamsParams Incomplete

func (c FtAggregateParamsParams) Nargs(nargs int64) FtAggregateParamsNargs {
	c.cs.s = append(c.cs.s, strconv.FormatInt(nargs, 10))
	return (FtAggregateParamsNargs)(c)
}

type FtAggregateQuery Incomplete

func (c FtAggregateQuery) Verbatim() FtAggregateVerbatim {
	c.cs.s = append(c.cs.s, "VERBATIM")
	return (FtAggregateVerbatim)(c)
}

func (c FtAggregateQuery) Scorer(scorer string) FtAggregateScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtAggregateScorer)(c)
}

func (c FtAggregateQuery) Timeout(timeout int64) FtAggregateTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtAggregateTimeout)(c)
}

func (c FtAggregateQuery) Inorder() FtAggregateInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtAggregateInorder)(c)
}

func (c FtAggregateQuery) Slop(slop int64) FtAggregateSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtAggregateSlop)(c)
}

func (c FtAggregateQuery) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateQuery) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateQuery) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateQuery) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateQuery) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateQuery) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateQuery) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateQuery) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateQuery) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateQuery) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateQuery) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateQuery) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateScorer Incomplete

func (c FtAggregateScorer) Timeout(timeout int64) FtAggregateTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtAggregateTimeout)(c)
}

func (c FtAggregateScorer) Inorder() FtAggregateInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtAggregateInorder)(c)
}

func (c FtAggregateScorer) Slop(slop int64) FtAggregateSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtAggregateSlop)(c)
}

func (c FtAggregateScorer) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateScorer) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateScorer) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateScorer) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateScorer) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateScorer) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateScorer) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateScorer) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateScorer) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateScorer) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateScorer) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateScorer) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateSlop Incomplete

func (c FtAggregateSlop) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateSlop) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateSlop) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateSlop) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateSlop) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateSlop) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateSlop) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateSlop) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateSlop) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateSlop) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateSlop) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateSlop) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateTimeout Incomplete

func (c FtAggregateTimeout) Inorder() FtAggregateInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtAggregateInorder)(c)
}

func (c FtAggregateTimeout) Slop(slop int64) FtAggregateSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtAggregateSlop)(c)
}

func (c FtAggregateTimeout) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateTimeout) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateTimeout) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateTimeout) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateTimeout) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateTimeout) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateTimeout) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateTimeout) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateTimeout) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateTimeout) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateTimeout) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateTimeout) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAggregateVerbatim Incomplete

func (c FtAggregateVerbatim) Scorer(scorer string) FtAggregateScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtAggregateScorer)(c)
}

func (c FtAggregateVerbatim) Timeout(timeout int64) FtAggregateTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtAggregateTimeout)(c)
}

func (c FtAggregateVerbatim) Inorder() FtAggregateInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtAggregateInorder)(c)
}

func (c FtAggregateVerbatim) Slop(slop int64) FtAggregateSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtAggregateSlop)(c)
}

func (c FtAggregateVerbatim) LoadAll() FtAggregateOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtAggregateOpLoadallLoadAll)(c)
}

func (c FtAggregateVerbatim) Load(count int64) FtAggregateOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtAggregateOpLoadLoad)(c)
}

func (c FtAggregateVerbatim) Apply(expression string) FtAggregateOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtAggregateOpApplyApply)(c)
}

func (c FtAggregateVerbatim) Groupby(nargs int64) FtAggregateOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpGroupbyGroupby)(c)
}

func (c FtAggregateVerbatim) Sortby(nargs int64) FtAggregateOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtAggregateOpSortbySortby)(c)
}

func (c FtAggregateVerbatim) Limit() FtAggregateOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtAggregateOpLimitLimit)(c)
}

func (c FtAggregateVerbatim) Filter(filter string) FtAggregateOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtAggregateOpFilter)(c)
}

func (c FtAggregateVerbatim) Withcursor() FtAggregateCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtAggregateCursorWithcursor)(c)
}

func (c FtAggregateVerbatim) Params() FtAggregateParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtAggregateParamsParams)(c)
}

func (c FtAggregateVerbatim) Addscores() FtAggregateAddscores {
	c.cs.s = append(c.cs.s, "ADDSCORES")
	return (FtAggregateAddscores)(c)
}

func (c FtAggregateVerbatim) Dialect(dialect int64) FtAggregateDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtAggregateDialect)(c)
}

func (c FtAggregateVerbatim) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAliasadd Incomplete

func (b Builder) FtAliasadd() (c FtAliasadd) {
	c = FtAliasadd{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.ALIASADD")
	return c
}

func (c FtAliasadd) Alias(alias string) FtAliasaddAlias {
	c.cs.s = append(c.cs.s, alias)
	return (FtAliasaddAlias)(c)
}

type FtAliasaddAlias Incomplete

func (c FtAliasaddAlias) Index(index string) FtAliasaddIndex {
	c.cs.s = append(c.cs.s, index)
	return (FtAliasaddIndex)(c)
}

type FtAliasaddIndex Incomplete

func (c FtAliasaddIndex) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAliasdel Incomplete

func (b Builder) FtAliasdel() (c FtAliasdel) {
	c = FtAliasdel{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.ALIASDEL")
	return c
}

func (c FtAliasdel) Alias(alias string) FtAliasdelAlias {
	c.cs.s = append(c.cs.s, alias)
	return (FtAliasdelAlias)(c)
}

type FtAliasdelAlias Incomplete

func (c FtAliasdelAlias) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAliasupdate Incomplete

func (b Builder) FtAliasupdate() (c FtAliasupdate) {
	c = FtAliasupdate{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.ALIASUPDATE")
	return c
}

func (c FtAliasupdate) Alias(alias string) FtAliasupdateAlias {
	c.cs.s = append(c.cs.s, alias)
	return (FtAliasupdateAlias)(c)
}

type FtAliasupdateAlias Incomplete

func (c FtAliasupdateAlias) Index(index string) FtAliasupdateIndex {
	c.cs.s = append(c.cs.s, index)
	return (FtAliasupdateIndex)(c)
}

type FtAliasupdateIndex Incomplete

func (c FtAliasupdateIndex) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAlter Incomplete

func (b Builder) FtAlter() (c FtAlter) {
	c = FtAlter{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.ALTER")
	return c
}

func (c FtAlter) Index(index string) FtAlterIndex {
	c.cs.s = append(c.cs.s, index)
	return (FtAlterIndex)(c)
}

type FtAlterAdd Incomplete

func (c FtAlterAdd) Field(field string) FtAlterField {
	c.cs.s = append(c.cs.s, field)
	return (FtAlterField)(c)
}

type FtAlterField Incomplete

func (c FtAlterField) Options(options ...string) FtAlterOptions {
	c.cs.s = append(c.cs.s, options...)
	return (FtAlterOptions)(c)
}

type FtAlterIndex Incomplete

func (c FtAlterIndex) Skipinitialscan() FtAlterSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtAlterSkipinitialscan)(c)
}

func (c FtAlterIndex) Schema() FtAlterSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtAlterSchema)(c)
}

type FtAlterOptions Incomplete

func (c FtAlterOptions) Options(options ...string) FtAlterOptions {
	c.cs.s = append(c.cs.s, options...)
	return c
}

func (c FtAlterOptions) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtAlterSchema Incomplete

func (c FtAlterSchema) Add() FtAlterAdd {
	c.cs.s = append(c.cs.s, "ADD")
	return (FtAlterAdd)(c)
}

type FtAlterSkipinitialscan Incomplete

func (c FtAlterSkipinitialscan) Schema() FtAlterSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtAlterSchema)(c)
}

type FtConfigGet Incomplete

func (b Builder) FtConfigGet() (c FtConfigGet) {
	c = FtConfigGet{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.CONFIG", "GET")
	return c
}

func (c FtConfigGet) Option(option string) FtConfigGetOption {
	c.cs.s = append(c.cs.s, option)
	return (FtConfigGetOption)(c)
}

type FtConfigGetOption Incomplete

func (c FtConfigGetOption) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtConfigHelp Incomplete

func (b Builder) FtConfigHelp() (c FtConfigHelp) {
	c = FtConfigHelp{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.CONFIG", "HELP")
	return c
}

func (c FtConfigHelp) Option(option string) FtConfigHelpOption {
	c.cs.s = append(c.cs.s, option)
	return (FtConfigHelpOption)(c)
}

type FtConfigHelpOption Incomplete

func (c FtConfigHelpOption) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtConfigSet Incomplete

func (b Builder) FtConfigSet() (c FtConfigSet) {
	c = FtConfigSet{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.CONFIG", "SET")
	return c
}

func (c FtConfigSet) Option(option string) FtConfigSetOption {
	c.cs.s = append(c.cs.s, option)
	return (FtConfigSetOption)(c)
}

type FtConfigSetOption Incomplete

func (c FtConfigSetOption) Value(value string) FtConfigSetValue {
	c.cs.s = append(c.cs.s, value)
	return (FtConfigSetValue)(c)
}

type FtConfigSetValue Incomplete

func (c FtConfigSetValue) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCreate Incomplete

func (b Builder) FtCreate() (c FtCreate) {
	c = FtCreate{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.CREATE")
	return c
}

func (c FtCreate) Index(index string) FtCreateIndex {
	c.cs.s = append(c.cs.s, index)
	return (FtCreateIndex)(c)
}

type FtCreateFieldAs Incomplete

func (c FtCreateFieldAs) Text() FtCreateFieldFieldTypeText {
	c.cs.s = append(c.cs.s, "TEXT")
	return (FtCreateFieldFieldTypeText)(c)
}

func (c FtCreateFieldAs) Tag() FtCreateFieldFieldTypeTag {
	c.cs.s = append(c.cs.s, "TAG")
	return (FtCreateFieldFieldTypeTag)(c)
}

func (c FtCreateFieldAs) Numeric() FtCreateFieldFieldTypeNumeric {
	c.cs.s = append(c.cs.s, "NUMERIC")
	return (FtCreateFieldFieldTypeNumeric)(c)
}

func (c FtCreateFieldAs) Geo() FtCreateFieldFieldTypeGeo {
	c.cs.s = append(c.cs.s, "GEO")
	return (FtCreateFieldFieldTypeGeo)(c)
}

func (c FtCreateFieldAs) Vector(algo string, nargs int64, args ...string) FtCreateFieldFieldTypeVector {
	c.cs.s = append(c.cs.s, "VECTOR", algo, strconv.FormatInt(nargs, 10))
	c.cs.s = append(c.cs.s, args...)
	return (FtCreateFieldFieldTypeVector)(c)
}

func (c FtCreateFieldAs) Geoshape() FtCreateFieldFieldTypeGeoshape {
	c.cs.s = append(c.cs.s, "GEOSHAPE")
	return (FtCreateFieldFieldTypeGeoshape)(c)
}

type FtCreateFieldFieldName Incomplete

func (c FtCreateFieldFieldName) As(alias string) FtCreateFieldAs {
	c.cs.s = append(c.cs.s, "AS", alias)
	return (FtCreateFieldAs)(c)
}

func (c FtCreateFieldFieldName) Text() FtCreateFieldFieldTypeText {
	c.cs.s = append(c.cs.s, "TEXT")
	return (FtCreateFieldFieldTypeText)(c)
}

func (c FtCreateFieldFieldName) Tag() FtCreateFieldFieldTypeTag {
	c.cs.s = append(c.cs.s, "TAG")
	return (FtCreateFieldFieldTypeTag)(c)
}

func (c FtCreateFieldFieldName) Numeric() FtCreateFieldFieldTypeNumeric {
	c.cs.s = append(c.cs.s, "NUMERIC")
	return (FtCreateFieldFieldTypeNumeric)(c)
}

func (c FtCreateFieldFieldName) Geo() FtCreateFieldFieldTypeGeo {
	c.cs.s = append(c.cs.s, "GEO")
	return (FtCreateFieldFieldTypeGeo)(c)
}

func (c FtCreateFieldFieldName) Vector(algo string, nargs int64, args ...string) FtCreateFieldFieldTypeVector {
	c.cs.s = append(c.cs.s, "VECTOR", algo, strconv.FormatInt(nargs, 10))
	c.cs.s = append(c.cs.s, args...)
	return (FtCreateFieldFieldTypeVector)(c)
}

func (c FtCreateFieldFieldName) Geoshape() FtCreateFieldFieldTypeGeoshape {
	c.cs.s = append(c.cs.s, "GEOSHAPE")
	return (FtCreateFieldFieldTypeGeoshape)(c)
}

type FtCreateFieldFieldTypeGeo Incomplete

func (c FtCreateFieldFieldTypeGeo) Sortable() FtCreateFieldOptionSortableSortable {
	c.cs.s = append(c.cs.s, "SORTABLE")
	return (FtCreateFieldOptionSortableSortable)(c)
}

func (c FtCreateFieldFieldTypeGeo) Noindex() FtCreateFieldOptionNoindex {
	c.cs.s = append(c.cs.s, "NOINDEX")
	return (FtCreateFieldOptionNoindex)(c)
}

func (c FtCreateFieldFieldTypeGeo) Nostem() FtCreateFieldOptionNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateFieldOptionNostem)(c)
}

func (c FtCreateFieldFieldTypeGeo) Phonetic(phonetic string) FtCreateFieldOptionPhonetic {
	c.cs.s = append(c.cs.s, "PHONETIC", phonetic)
	return (FtCreateFieldOptionPhonetic)(c)
}

func (c FtCreateFieldFieldTypeGeo) Weight(weight float64) FtCreateFieldOptionWeight {
	c.cs.s = append(c.cs.s, "WEIGHT", strconv.FormatFloat(weight, 'f', -1, 64))
	return (FtCreateFieldOptionWeight)(c)
}

func (c FtCreateFieldFieldTypeGeo) Separator(separator string) FtCreateFieldOptionSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtCreateFieldOptionSeparator)(c)
}

func (c FtCreateFieldFieldTypeGeo) Casesensitive() FtCreateFieldOptionCasesensitive {
	c.cs.s = append(c.cs.s, "CASESENSITIVE")
	return (FtCreateFieldOptionCasesensitive)(c)
}

func (c FtCreateFieldFieldTypeGeo) Withsuffixtrie() FtCreateFieldOptionWithsuffixtrie {
	c.cs.s = append(c.cs.s, "WITHSUFFIXTRIE")
	return (FtCreateFieldOptionWithsuffixtrie)(c)
}

func (c FtCreateFieldFieldTypeGeo) Nosuffixtrie() FtCreateFieldOptionNosuffixtrie {
	c.cs.s = append(c.cs.s, "NOSUFFIXTRIE")
	return (FtCreateFieldOptionNosuffixtrie)(c)
}

func (c FtCreateFieldFieldTypeGeo) Indexempty() FtCreateFieldOptionIndexempty {
	c.cs.s = append(c.cs.s, "INDEXEMPTY")
	return (FtCreateFieldOptionIndexempty)(c)
}

func (c FtCreateFieldFieldTypeGeo) Indexmissing() FtCreateFieldOptionIndexmissing {
	c.cs.s = append(c.cs.s, "INDEXMISSING")
	return (FtCreateFieldOptionIndexmissing)(c)
}

func (c FtCreateFieldFieldTypeGeo) FieldName(fieldName string) FtCreateFieldFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtCreateFieldFieldName)(c)
}

func (c FtCreateFieldFieldTypeGeo) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCreateFieldFieldTypeGeoshape Incomplete

func (c FtCreateFieldFieldTypeGeoshape) Sortable() FtCreateFieldOptionSortableSortable {
	c.cs.s = append(c.cs.s, "SORTABLE")
	return (FtCreateFieldOptionSortableSortable)(c)
}

func (c FtCreateFieldFieldTypeGeoshape) Noindex() FtCreateFieldOptionNoindex {
	c.cs.s = append(c.cs.s, "NOINDEX")
	return (FtCreateFieldOptionNoindex)(c)
}

func (c FtCreateFieldFieldTypeGeoshape) Nostem() FtCreateFieldOptionNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateFieldOptionNostem)(c)
}

func (c FtCreateFieldFieldTypeGeoshape) Phonetic(phonetic string) FtCreateFieldOptionPhonetic {
	c.cs.s = append(c.cs.s, "PHONETIC", phonetic)
	return (FtCreateFieldOptionPhonetic)(c)
}

func (c FtCreateFieldFieldTypeGeoshape) Weight(weight float64) FtCreateFieldOptionWeight {
	c.cs.s = append(c.cs.s, "WEIGHT", strconv.FormatFloat(weight, 'f', -1, 64))
	return (FtCreateFieldOptionWeight)(c)
}

func (c FtCreateFieldFieldTypeGeoshape) Separator(separator string) FtCreateFieldOptionSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtCreateFieldOptionSeparator)(c)
}

func (c FtCreateFieldFieldTypeGeoshape) Casesensitive() FtCreateFieldOptionCasesensitive {
	c.cs.s = append(c.cs.s, "CASESENSITIVE")
	return (FtCreateFieldOptionCasesensitive)(c)
}

func (c FtCreateFieldFieldTypeGeoshape) Withsuffixtrie() FtCreateFieldOptionWithsuffixtrie {
	c.cs.s = append(c.cs.s, "WITHSUFFIXTRIE")
	return (FtCreateFieldOptionWithsuffixtrie)(c)
}

func (c FtCreateFieldFieldTypeGeoshape) Nosuffixtrie() FtCreateFieldOptionNosuffixtrie {
	c.cs.s = append(c.cs.s, "NOSUFFIXTRIE")
	return (FtCreateFieldOptionNosuffixtrie)(c)
}

func (c FtCreateFieldFieldTypeGeoshape) Indexempty() FtCreateFieldOptionIndexempty {
	c.cs.s = append(c.cs.s, "INDEXEMPTY")
	return (FtCreateFieldOptionIndexempty)(c)
}

func (c FtCreateFieldFieldTypeGeoshape) Indexmissing() FtCreateFieldOptionIndexmissing {
	c.cs.s = append(c.cs.s, "INDEXMISSING")
	return (FtCreateFieldOptionIndexmissing)(c)
}

func (c FtCreateFieldFieldTypeGeoshape) FieldName(fieldName string) FtCreateFieldFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtCreateFieldFieldName)(c)
}

func (c FtCreateFieldFieldTypeGeoshape) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCreateFieldFieldTypeNumeric Incomplete

func (c FtCreateFieldFieldTypeNumeric) Sortable() FtCreateFieldOptionSortableSortable {
	c.cs.s = append(c.cs.s, "SORTABLE")
	return (FtCreateFieldOptionSortableSortable)(c)
}

func (c FtCreateFieldFieldTypeNumeric) Noindex() FtCreateFieldOptionNoindex {
	c.cs.s = append(c.cs.s, "NOINDEX")
	return (FtCreateFieldOptionNoindex)(c)
}

func (c FtCreateFieldFieldTypeNumeric) Nostem() FtCreateFieldOptionNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateFieldOptionNostem)(c)
}

func (c FtCreateFieldFieldTypeNumeric) Phonetic(phonetic string) FtCreateFieldOptionPhonetic {
	c.cs.s = append(c.cs.s, "PHONETIC", phonetic)
	return (FtCreateFieldOptionPhonetic)(c)
}

func (c FtCreateFieldFieldTypeNumeric) Weight(weight float64) FtCreateFieldOptionWeight {
	c.cs.s = append(c.cs.s, "WEIGHT", strconv.FormatFloat(weight, 'f', -1, 64))
	return (FtCreateFieldOptionWeight)(c)
}

func (c FtCreateFieldFieldTypeNumeric) Separator(separator string) FtCreateFieldOptionSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtCreateFieldOptionSeparator)(c)
}

func (c FtCreateFieldFieldTypeNumeric) Casesensitive() FtCreateFieldOptionCasesensitive {
	c.cs.s = append(c.cs.s, "CASESENSITIVE")
	return (FtCreateFieldOptionCasesensitive)(c)
}

func (c FtCreateFieldFieldTypeNumeric) Withsuffixtrie() FtCreateFieldOptionWithsuffixtrie {
	c.cs.s = append(c.cs.s, "WITHSUFFIXTRIE")
	return (FtCreateFieldOptionWithsuffixtrie)(c)
}

func (c FtCreateFieldFieldTypeNumeric) Nosuffixtrie() FtCreateFieldOptionNosuffixtrie {
	c.cs.s = append(c.cs.s, "NOSUFFIXTRIE")
	return (FtCreateFieldOptionNosuffixtrie)(c)
}

func (c FtCreateFieldFieldTypeNumeric) Indexempty() FtCreateFieldOptionIndexempty {
	c.cs.s = append(c.cs.s, "INDEXEMPTY")
	return (FtCreateFieldOptionIndexempty)(c)
}

func (c FtCreateFieldFieldTypeNumeric) Indexmissing() FtCreateFieldOptionIndexmissing {
	c.cs.s = append(c.cs.s, "INDEXMISSING")
	return (FtCreateFieldOptionIndexmissing)(c)
}

func (c FtCreateFieldFieldTypeNumeric) FieldName(fieldName string) FtCreateFieldFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtCreateFieldFieldName)(c)
}

func (c FtCreateFieldFieldTypeNumeric) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCreateFieldFieldTypeTag Incomplete

func (c FtCreateFieldFieldTypeTag) Sortable() FtCreateFieldOptionSortableSortable {
	c.cs.s = append(c.cs.s, "SORTABLE")
	return (FtCreateFieldOptionSortableSortable)(c)
}

func (c FtCreateFieldFieldTypeTag) Noindex() FtCreateFieldOptionNoindex {
	c.cs.s = append(c.cs.s, "NOINDEX")
	return (FtCreateFieldOptionNoindex)(c)
}

func (c FtCreateFieldFieldTypeTag) Nostem() FtCreateFieldOptionNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateFieldOptionNostem)(c)
}

func (c FtCreateFieldFieldTypeTag) Phonetic(phonetic string) FtCreateFieldOptionPhonetic {
	c.cs.s = append(c.cs.s, "PHONETIC", phonetic)
	return (FtCreateFieldOptionPhonetic)(c)
}

func (c FtCreateFieldFieldTypeTag) Weight(weight float64) FtCreateFieldOptionWeight {
	c.cs.s = append(c.cs.s, "WEIGHT", strconv.FormatFloat(weight, 'f', -1, 64))
	return (FtCreateFieldOptionWeight)(c)
}

func (c FtCreateFieldFieldTypeTag) Separator(separator string) FtCreateFieldOptionSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtCreateFieldOptionSeparator)(c)
}

func (c FtCreateFieldFieldTypeTag) Casesensitive() FtCreateFieldOptionCasesensitive {
	c.cs.s = append(c.cs.s, "CASESENSITIVE")
	return (FtCreateFieldOptionCasesensitive)(c)
}

func (c FtCreateFieldFieldTypeTag) Withsuffixtrie() FtCreateFieldOptionWithsuffixtrie {
	c.cs.s = append(c.cs.s, "WITHSUFFIXTRIE")
	return (FtCreateFieldOptionWithsuffixtrie)(c)
}

func (c FtCreateFieldFieldTypeTag) Nosuffixtrie() FtCreateFieldOptionNosuffixtrie {
	c.cs.s = append(c.cs.s, "NOSUFFIXTRIE")
	return (FtCreateFieldOptionNosuffixtrie)(c)
}

func (c FtCreateFieldFieldTypeTag) Indexempty() FtCreateFieldOptionIndexempty {
	c.cs.s = append(c.cs.s, "INDEXEMPTY")
	return (FtCreateFieldOptionIndexempty)(c)
}

func (c FtCreateFieldFieldTypeTag) Indexmissing() FtCreateFieldOptionIndexmissing {
	c.cs.s = append(c.cs.s, "INDEXMISSING")
	return (FtCreateFieldOptionIndexmissing)(c)
}

func (c FtCreateFieldFieldTypeTag) FieldName(fieldName string) FtCreateFieldFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtCreateFieldFieldName)(c)
}

func (c FtCreateFieldFieldTypeTag) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCreateFieldFieldTypeText Incomplete

func (c FtCreateFieldFieldTypeText) Sortable() FtCreateFieldOptionSortableSortable {
	c.cs.s = append(c.cs.s, "SORTABLE")
	return (FtCreateFieldOptionSortableSortable)(c)
}

func (c FtCreateFieldFieldTypeText) Noindex() FtCreateFieldOptionNoindex {
	c.cs.s = append(c.cs.s, "NOINDEX")
	return (FtCreateFieldOptionNoindex)(c)
}

func (c FtCreateFieldFieldTypeText) Nostem() FtCreateFieldOptionNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateFieldOptionNostem)(c)
}

func (c FtCreateFieldFieldTypeText) Phonetic(phonetic string) FtCreateFieldOptionPhonetic {
	c.cs.s = append(c.cs.s, "PHONETIC", phonetic)
	return (FtCreateFieldOptionPhonetic)(c)
}

func (c FtCreateFieldFieldTypeText) Weight(weight float64) FtCreateFieldOptionWeight {
	c.cs.s = append(c.cs.s, "WEIGHT", strconv.FormatFloat(weight, 'f', -1, 64))
	return (FtCreateFieldOptionWeight)(c)
}

func (c FtCreateFieldFieldTypeText) Separator(separator string) FtCreateFieldOptionSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtCreateFieldOptionSeparator)(c)
}

func (c FtCreateFieldFieldTypeText) Casesensitive() FtCreateFieldOptionCasesensitive {
	c.cs.s = append(c.cs.s, "CASESENSITIVE")
	return (FtCreateFieldOptionCasesensitive)(c)
}

func (c FtCreateFieldFieldTypeText) Withsuffixtrie() FtCreateFieldOptionWithsuffixtrie {
	c.cs.s = append(c.cs.s, "WITHSUFFIXTRIE")
	return (FtCreateFieldOptionWithsuffixtrie)(c)
}

func (c FtCreateFieldFieldTypeText) Nosuffixtrie() FtCreateFieldOptionNosuffixtrie {
	c.cs.s = append(c.cs.s, "NOSUFFIXTRIE")
	return (FtCreateFieldOptionNosuffixtrie)(c)
}

func (c FtCreateFieldFieldTypeText) Indexempty() FtCreateFieldOptionIndexempty {
	c.cs.s = append(c.cs.s, "INDEXEMPTY")
	return (FtCreateFieldOptionIndexempty)(c)
}

func (c FtCreateFieldFieldTypeText) Indexmissing() FtCreateFieldOptionIndexmissing {
	c.cs.s = append(c.cs.s, "INDEXMISSING")
	return (FtCreateFieldOptionIndexmissing)(c)
}

func (c FtCreateFieldFieldTypeText) FieldName(fieldName string) FtCreateFieldFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtCreateFieldFieldName)(c)
}

func (c FtCreateFieldFieldTypeText) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCreateFieldFieldTypeVector Incomplete

func (c FtCreateFieldFieldTypeVector) Sortable() FtCreateFieldOptionSortableSortable {
	c.cs.s = append(c.cs.s, "SORTABLE")
	return (FtCreateFieldOptionSortableSortable)(c)
}

func (c FtCreateFieldFieldTypeVector) Noindex() FtCreateFieldOptionNoindex {
	c.cs.s = append(c.cs.s, "NOINDEX")
	return (FtCreateFieldOptionNoindex)(c)
}

func (c FtCreateFieldFieldTypeVector) Nostem() FtCreateFieldOptionNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateFieldOptionNostem)(c)
}

func (c FtCreateFieldFieldTypeVector) Phonetic(phonetic string) FtCreateFieldOptionPhonetic {
	c.cs.s = append(c.cs.s, "PHONETIC", phonetic)
	return (FtCreateFieldOptionPhonetic)(c)
}

func (c FtCreateFieldFieldTypeVector) Weight(weight float64) FtCreateFieldOptionWeight {
	c.cs.s = append(c.cs.s, "WEIGHT", strconv.FormatFloat(weight, 'f', -1, 64))
	return (FtCreateFieldOptionWeight)(c)
}

func (c FtCreateFieldFieldTypeVector) Separator(separator string) FtCreateFieldOptionSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtCreateFieldOptionSeparator)(c)
}

func (c FtCreateFieldFieldTypeVector) Casesensitive() FtCreateFieldOptionCasesensitive {
	c.cs.s = append(c.cs.s, "CASESENSITIVE")
	return (FtCreateFieldOptionCasesensitive)(c)
}

func (c FtCreateFieldFieldTypeVector) Withsuffixtrie() FtCreateFieldOptionWithsuffixtrie {
	c.cs.s = append(c.cs.s, "WITHSUFFIXTRIE")
	return (FtCreateFieldOptionWithsuffixtrie)(c)
}

func (c FtCreateFieldFieldTypeVector) Nosuffixtrie() FtCreateFieldOptionNosuffixtrie {
	c.cs.s = append(c.cs.s, "NOSUFFIXTRIE")
	return (FtCreateFieldOptionNosuffixtrie)(c)
}

func (c FtCreateFieldFieldTypeVector) Indexempty() FtCreateFieldOptionIndexempty {
	c.cs.s = append(c.cs.s, "INDEXEMPTY")
	return (FtCreateFieldOptionIndexempty)(c)
}

func (c FtCreateFieldFieldTypeVector) Indexmissing() FtCreateFieldOptionIndexmissing {
	c.cs.s = append(c.cs.s, "INDEXMISSING")
	return (FtCreateFieldOptionIndexmissing)(c)
}

func (c FtCreateFieldFieldTypeVector) FieldName(fieldName string) FtCreateFieldFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtCreateFieldFieldName)(c)
}

func (c FtCreateFieldFieldTypeVector) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCreateFieldOptionCasesensitive Incomplete

func (c FtCreateFieldOptionCasesensitive) Withsuffixtrie() FtCreateFieldOptionWithsuffixtrie {
	c.cs.s = append(c.cs.s, "WITHSUFFIXTRIE")
	return (FtCreateFieldOptionWithsuffixtrie)(c)
}

func (c FtCreateFieldOptionCasesensitive) Nosuffixtrie() FtCreateFieldOptionNosuffixtrie {
	c.cs.s = append(c.cs.s, "NOSUFFIXTRIE")
	return (FtCreateFieldOptionNosuffixtrie)(c)
}

func (c FtCreateFieldOptionCasesensitive) Indexempty() FtCreateFieldOptionIndexempty {
	c.cs.s = append(c.cs.s, "INDEXEMPTY")
	return (FtCreateFieldOptionIndexempty)(c)
}

func (c FtCreateFieldOptionCasesensitive) Indexmissing() FtCreateFieldOptionIndexmissing {
	c.cs.s = append(c.cs.s, "INDEXMISSING")
	return (FtCreateFieldOptionIndexmissing)(c)
}

func (c FtCreateFieldOptionCasesensitive) Sortable() FtCreateFieldOptionSortableSortable {
	c.cs.s = append(c.cs.s, "SORTABLE")
	return (FtCreateFieldOptionSortableSortable)(c)
}

func (c FtCreateFieldOptionCasesensitive) Noindex() FtCreateFieldOptionNoindex {
	c.cs.s = append(c.cs.s, "NOINDEX")
	return (FtCreateFieldOptionNoindex)(c)
}

func (c FtCreateFieldOptionCasesensitive) Nostem() FtCreateFieldOptionNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateFieldOptionNostem)(c)
}

func (c FtCreateFieldOptionCasesensitive) Phonetic(phonetic string) FtCreateFieldOptionPhonetic {
	c.cs.s = append(c.cs.s, "PHONETIC", phonetic)
	return (FtCreateFieldOptionPhonetic)(c)
}

func (c FtCreateFieldOptionCasesensitive) Weight(weight float64) FtCreateFieldOptionWeight {
	c.cs.s = append(c.cs.s, "WEIGHT", strconv.FormatFloat(weight, 'f', -1, 64))
	return (FtCreateFieldOptionWeight)(c)
}

func (c FtCreateFieldOptionCasesensitive) Separator(separator string) FtCreateFieldOptionSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtCreateFieldOptionSeparator)(c)
}

func (c FtCreateFieldOptionCasesensitive) Casesensitive() FtCreateFieldOptionCasesensitive {
	c.cs.s = append(c.cs.s, "CASESENSITIVE")
	return c
}

func (c FtCreateFieldOptionCasesensitive) FieldName(fieldName string) FtCreateFieldFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtCreateFieldFieldName)(c)
}

func (c FtCreateFieldOptionCasesensitive) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCreateFieldOptionIndexempty Incomplete

func (c FtCreateFieldOptionIndexempty) Indexmissing() FtCreateFieldOptionIndexmissing {
	c.cs.s = append(c.cs.s, "INDEXMISSING")
	return (FtCreateFieldOptionIndexmissing)(c)
}

func (c FtCreateFieldOptionIndexempty) Sortable() FtCreateFieldOptionSortableSortable {
	c.cs.s = append(c.cs.s, "SORTABLE")
	return (FtCreateFieldOptionSortableSortable)(c)
}

func (c FtCreateFieldOptionIndexempty) Noindex() FtCreateFieldOptionNoindex {
	c.cs.s = append(c.cs.s, "NOINDEX")
	return (FtCreateFieldOptionNoindex)(c)
}

func (c FtCreateFieldOptionIndexempty) Nostem() FtCreateFieldOptionNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateFieldOptionNostem)(c)
}

func (c FtCreateFieldOptionIndexempty) Phonetic(phonetic string) FtCreateFieldOptionPhonetic {
	c.cs.s = append(c.cs.s, "PHONETIC", phonetic)
	return (FtCreateFieldOptionPhonetic)(c)
}

func (c FtCreateFieldOptionIndexempty) Weight(weight float64) FtCreateFieldOptionWeight {
	c.cs.s = append(c.cs.s, "WEIGHT", strconv.FormatFloat(weight, 'f', -1, 64))
	return (FtCreateFieldOptionWeight)(c)
}

func (c FtCreateFieldOptionIndexempty) Separator(separator string) FtCreateFieldOptionSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtCreateFieldOptionSeparator)(c)
}

func (c FtCreateFieldOptionIndexempty) Casesensitive() FtCreateFieldOptionCasesensitive {
	c.cs.s = append(c.cs.s, "CASESENSITIVE")
	return (FtCreateFieldOptionCasesensitive)(c)
}

func (c FtCreateFieldOptionIndexempty) Withsuffixtrie() FtCreateFieldOptionWithsuffixtrie {
	c.cs.s = append(c.cs.s, "WITHSUFFIXTRIE")
	return (FtCreateFieldOptionWithsuffixtrie)(c)
}

func (c FtCreateFieldOptionIndexempty) Nosuffixtrie() FtCreateFieldOptionNosuffixtrie {
	c.cs.s = append(c.cs.s, "NOSUFFIXTRIE")
	return (FtCreateFieldOptionNosuffixtrie)(c)
}

func (c FtCreateFieldOptionIndexempty) Indexempty() FtCreateFieldOptionIndexempty {
	c.cs.s = append(c.cs.s, "INDEXEMPTY")
	return c
}

func (c FtCreateFieldOptionIndexempty) FieldName(fieldName string) FtCreateFieldFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtCreateFieldFieldName)(c)
}

func (c FtCreateFieldOptionIndexempty) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCreateFieldOptionIndexmissing Incomplete

func (c FtCreateFieldOptionIndexmissing) Sortable() FtCreateFieldOptionSortableSortable {
	c.cs.s = append(c.cs.s, "SORTABLE")
	return (FtCreateFieldOptionSortableSortable)(c)
}

func (c FtCreateFieldOptionIndexmissing) Noindex() FtCreateFieldOptionNoindex {
	c.cs.s = append(c.cs.s, "NOINDEX")
	return (FtCreateFieldOptionNoindex)(c)
}

func (c FtCreateFieldOptionIndexmissing) Nostem() FtCreateFieldOptionNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateFieldOptionNostem)(c)
}

func (c FtCreateFieldOptionIndexmissing) Phonetic(phonetic string) FtCreateFieldOptionPhonetic {
	c.cs.s = append(c.cs.s, "PHONETIC", phonetic)
	return (FtCreateFieldOptionPhonetic)(c)
}

func (c FtCreateFieldOptionIndexmissing) Weight(weight float64) FtCreateFieldOptionWeight {
	c.cs.s = append(c.cs.s, "WEIGHT", strconv.FormatFloat(weight, 'f', -1, 64))
	return (FtCreateFieldOptionWeight)(c)
}

func (c FtCreateFieldOptionIndexmissing) Separator(separator string) FtCreateFieldOptionSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtCreateFieldOptionSeparator)(c)
}

func (c FtCreateFieldOptionIndexmissing) Casesensitive() FtCreateFieldOptionCasesensitive {
	c.cs.s = append(c.cs.s, "CASESENSITIVE")
	return (FtCreateFieldOptionCasesensitive)(c)
}

func (c FtCreateFieldOptionIndexmissing) Withsuffixtrie() FtCreateFieldOptionWithsuffixtrie {
	c.cs.s = append(c.cs.s, "WITHSUFFIXTRIE")
	return (FtCreateFieldOptionWithsuffixtrie)(c)
}

func (c FtCreateFieldOptionIndexmissing) Nosuffixtrie() FtCreateFieldOptionNosuffixtrie {
	c.cs.s = append(c.cs.s, "NOSUFFIXTRIE")
	return (FtCreateFieldOptionNosuffixtrie)(c)
}

func (c FtCreateFieldOptionIndexmissing) Indexempty() FtCreateFieldOptionIndexempty {
	c.cs.s = append(c.cs.s, "INDEXEMPTY")
	return (FtCreateFieldOptionIndexempty)(c)
}

func (c FtCreateFieldOptionIndexmissing) Indexmissing() FtCreateFieldOptionIndexmissing {
	c.cs.s = append(c.cs.s, "INDEXMISSING")
	return c
}

func (c FtCreateFieldOptionIndexmissing) FieldName(fieldName string) FtCreateFieldFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtCreateFieldFieldName)(c)
}

func (c FtCreateFieldOptionIndexmissing) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCreateFieldOptionNoindex Incomplete

func (c FtCreateFieldOptionNoindex) Nostem() FtCreateFieldOptionNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateFieldOptionNostem)(c)
}

func (c FtCreateFieldOptionNoindex) Phonetic(phonetic string) FtCreateFieldOptionPhonetic {
	c.cs.s = append(c.cs.s, "PHONETIC", phonetic)
	return (FtCreateFieldOptionPhonetic)(c)
}

func (c FtCreateFieldOptionNoindex) Weight(weight float64) FtCreateFieldOptionWeight {
	c.cs.s = append(c.cs.s, "WEIGHT", strconv.FormatFloat(weight, 'f', -1, 64))
	return (FtCreateFieldOptionWeight)(c)
}

func (c FtCreateFieldOptionNoindex) Separator(separator string) FtCreateFieldOptionSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtCreateFieldOptionSeparator)(c)
}

func (c FtCreateFieldOptionNoindex) Casesensitive() FtCreateFieldOptionCasesensitive {
	c.cs.s = append(c.cs.s, "CASESENSITIVE")
	return (FtCreateFieldOptionCasesensitive)(c)
}

func (c FtCreateFieldOptionNoindex) Withsuffixtrie() FtCreateFieldOptionWithsuffixtrie {
	c.cs.s = append(c.cs.s, "WITHSUFFIXTRIE")
	return (FtCreateFieldOptionWithsuffixtrie)(c)
}

func (c FtCreateFieldOptionNoindex) Nosuffixtrie() FtCreateFieldOptionNosuffixtrie {
	c.cs.s = append(c.cs.s, "NOSUFFIXTRIE")
	return (FtCreateFieldOptionNosuffixtrie)(c)
}

func (c FtCreateFieldOptionNoindex) Indexempty() FtCreateFieldOptionIndexempty {
	c.cs.s = append(c.cs.s, "INDEXEMPTY")
	return (FtCreateFieldOptionIndexempty)(c)
}

func (c FtCreateFieldOptionNoindex) Indexmissing() FtCreateFieldOptionIndexmissing {
	c.cs.s = append(c.cs.s, "INDEXMISSING")
	return (FtCreateFieldOptionIndexmissing)(c)
}

func (c FtCreateFieldOptionNoindex) Sortable() FtCreateFieldOptionSortableSortable {
	c.cs.s = append(c.cs.s, "SORTABLE")
	return (FtCreateFieldOptionSortableSortable)(c)
}

func (c FtCreateFieldOptionNoindex) Noindex() FtCreateFieldOptionNoindex {
	c.cs.s = append(c.cs.s, "NOINDEX")
	return c
}

func (c FtCreateFieldOptionNoindex) FieldName(fieldName string) FtCreateFieldFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtCreateFieldFieldName)(c)
}

func (c FtCreateFieldOptionNoindex) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCreateFieldOptionNostem Incomplete

func (c FtCreateFieldOptionNostem) Phonetic(phonetic string) FtCreateFieldOptionPhonetic {
	c.cs.s = append(c.cs.s, "PHONETIC", phonetic)
	return (FtCreateFieldOptionPhonetic)(c)
}

func (c FtCreateFieldOptionNostem) Weight(weight float64) FtCreateFieldOptionWeight {
	c.cs.s = append(c.cs.s, "WEIGHT", strconv.FormatFloat(weight, 'f', -1, 64))
	return (FtCreateFieldOptionWeight)(c)
}

func (c FtCreateFieldOptionNostem) Separator(separator string) FtCreateFieldOptionSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtCreateFieldOptionSeparator)(c)
}

func (c FtCreateFieldOptionNostem) Casesensitive() FtCreateFieldOptionCasesensitive {
	c.cs.s = append(c.cs.s, "CASESENSITIVE")
	return (FtCreateFieldOptionCasesensitive)(c)
}

func (c FtCreateFieldOptionNostem) Withsuffixtrie() FtCreateFieldOptionWithsuffixtrie {
	c.cs.s = append(c.cs.s, "WITHSUFFIXTRIE")
	return (FtCreateFieldOptionWithsuffixtrie)(c)
}

func (c FtCreateFieldOptionNostem) Nosuffixtrie() FtCreateFieldOptionNosuffixtrie {
	c.cs.s = append(c.cs.s, "NOSUFFIXTRIE")
	return (FtCreateFieldOptionNosuffixtrie)(c)
}

func (c FtCreateFieldOptionNostem) Indexempty() FtCreateFieldOptionIndexempty {
	c.cs.s = append(c.cs.s, "INDEXEMPTY")
	return (FtCreateFieldOptionIndexempty)(c)
}

func (c FtCreateFieldOptionNostem) Indexmissing() FtCreateFieldOptionIndexmissing {
	c.cs.s = append(c.cs.s, "INDEXMISSING")
	return (FtCreateFieldOptionIndexmissing)(c)
}

func (c FtCreateFieldOptionNostem) Sortable() FtCreateFieldOptionSortableSortable {
	c.cs.s = append(c.cs.s, "SORTABLE")
	return (FtCreateFieldOptionSortableSortable)(c)
}

func (c FtCreateFieldOptionNostem) Noindex() FtCreateFieldOptionNoindex {
	c.cs.s = append(c.cs.s, "NOINDEX")
	return (FtCreateFieldOptionNoindex)(c)
}

func (c FtCreateFieldOptionNostem) Nostem() FtCreateFieldOptionNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return c
}

func (c FtCreateFieldOptionNostem) FieldName(fieldName string) FtCreateFieldFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtCreateFieldFieldName)(c)
}

func (c FtCreateFieldOptionNostem) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCreateFieldOptionNosuffixtrie Incomplete

func (c FtCreateFieldOptionNosuffixtrie) Indexempty() FtCreateFieldOptionIndexempty {
	c.cs.s = append(c.cs.s, "INDEXEMPTY")
	return (FtCreateFieldOptionIndexempty)(c)
}

func (c FtCreateFieldOptionNosuffixtrie) Indexmissing() FtCreateFieldOptionIndexmissing {
	c.cs.s = append(c.cs.s, "INDEXMISSING")
	return (FtCreateFieldOptionIndexmissing)(c)
}

func (c FtCreateFieldOptionNosuffixtrie) Sortable() FtCreateFieldOptionSortableSortable {
	c.cs.s = append(c.cs.s, "SORTABLE")
	return (FtCreateFieldOptionSortableSortable)(c)
}

func (c FtCreateFieldOptionNosuffixtrie) Noindex() FtCreateFieldOptionNoindex {
	c.cs.s = append(c.cs.s, "NOINDEX")
	return (FtCreateFieldOptionNoindex)(c)
}

func (c FtCreateFieldOptionNosuffixtrie) Nostem() FtCreateFieldOptionNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateFieldOptionNostem)(c)
}

func (c FtCreateFieldOptionNosuffixtrie) Phonetic(phonetic string) FtCreateFieldOptionPhonetic {
	c.cs.s = append(c.cs.s, "PHONETIC", phonetic)
	return (FtCreateFieldOptionPhonetic)(c)
}

func (c FtCreateFieldOptionNosuffixtrie) Weight(weight float64) FtCreateFieldOptionWeight {
	c.cs.s = append(c.cs.s, "WEIGHT", strconv.FormatFloat(weight, 'f', -1, 64))
	return (FtCreateFieldOptionWeight)(c)
}

func (c FtCreateFieldOptionNosuffixtrie) Separator(separator string) FtCreateFieldOptionSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtCreateFieldOptionSeparator)(c)
}

func (c FtCreateFieldOptionNosuffixtrie) Casesensitive() FtCreateFieldOptionCasesensitive {
	c.cs.s = append(c.cs.s, "CASESENSITIVE")
	return (FtCreateFieldOptionCasesensitive)(c)
}

func (c FtCreateFieldOptionNosuffixtrie) Withsuffixtrie() FtCreateFieldOptionWithsuffixtrie {
	c.cs.s = append(c.cs.s, "WITHSUFFIXTRIE")
	return (FtCreateFieldOptionWithsuffixtrie)(c)
}

func (c FtCreateFieldOptionNosuffixtrie) Nosuffixtrie() FtCreateFieldOptionNosuffixtrie {
	c.cs.s = append(c.cs.s, "NOSUFFIXTRIE")
	return c
}

func (c FtCreateFieldOptionNosuffixtrie) FieldName(fieldName string) FtCreateFieldFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtCreateFieldFieldName)(c)
}

func (c FtCreateFieldOptionNosuffixtrie) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCreateFieldOptionPhonetic Incomplete

func (c FtCreateFieldOptionPhonetic) Weight(weight float64) FtCreateFieldOptionWeight {
	c.cs.s = append(c.cs.s, "WEIGHT", strconv.FormatFloat(weight, 'f', -1, 64))
	return (FtCreateFieldOptionWeight)(c)
}

func (c FtCreateFieldOptionPhonetic) Separator(separator string) FtCreateFieldOptionSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtCreateFieldOptionSeparator)(c)
}

func (c FtCreateFieldOptionPhonetic) Casesensitive() FtCreateFieldOptionCasesensitive {
	c.cs.s = append(c.cs.s, "CASESENSITIVE")
	return (FtCreateFieldOptionCasesensitive)(c)
}

func (c FtCreateFieldOptionPhonetic) Withsuffixtrie() FtCreateFieldOptionWithsuffixtrie {
	c.cs.s = append(c.cs.s, "WITHSUFFIXTRIE")
	return (FtCreateFieldOptionWithsuffixtrie)(c)
}

func (c FtCreateFieldOptionPhonetic) Nosuffixtrie() FtCreateFieldOptionNosuffixtrie {
	c.cs.s = append(c.cs.s, "NOSUFFIXTRIE")
	return (FtCreateFieldOptionNosuffixtrie)(c)
}

func (c FtCreateFieldOptionPhonetic) Indexempty() FtCreateFieldOptionIndexempty {
	c.cs.s = append(c.cs.s, "INDEXEMPTY")
	return (FtCreateFieldOptionIndexempty)(c)
}

func (c FtCreateFieldOptionPhonetic) Indexmissing() FtCreateFieldOptionIndexmissing {
	c.cs.s = append(c.cs.s, "INDEXMISSING")
	return (FtCreateFieldOptionIndexmissing)(c)
}

func (c FtCreateFieldOptionPhonetic) Sortable() FtCreateFieldOptionSortableSortable {
	c.cs.s = append(c.cs.s, "SORTABLE")
	return (FtCreateFieldOptionSortableSortable)(c)
}

func (c FtCreateFieldOptionPhonetic) Noindex() FtCreateFieldOptionNoindex {
	c.cs.s = append(c.cs.s, "NOINDEX")
	return (FtCreateFieldOptionNoindex)(c)
}

func (c FtCreateFieldOptionPhonetic) Nostem() FtCreateFieldOptionNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateFieldOptionNostem)(c)
}

func (c FtCreateFieldOptionPhonetic) Phonetic(phonetic string) FtCreateFieldOptionPhonetic {
	c.cs.s = append(c.cs.s, "PHONETIC", phonetic)
	return c
}

func (c FtCreateFieldOptionPhonetic) FieldName(fieldName string) FtCreateFieldFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtCreateFieldFieldName)(c)
}

func (c FtCreateFieldOptionPhonetic) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCreateFieldOptionSeparator Incomplete

func (c FtCreateFieldOptionSeparator) Casesensitive() FtCreateFieldOptionCasesensitive {
	c.cs.s = append(c.cs.s, "CASESENSITIVE")
	return (FtCreateFieldOptionCasesensitive)(c)
}

func (c FtCreateFieldOptionSeparator) Withsuffixtrie() FtCreateFieldOptionWithsuffixtrie {
	c.cs.s = append(c.cs.s, "WITHSUFFIXTRIE")
	return (FtCreateFieldOptionWithsuffixtrie)(c)
}

func (c FtCreateFieldOptionSeparator) Nosuffixtrie() FtCreateFieldOptionNosuffixtrie {
	c.cs.s = append(c.cs.s, "NOSUFFIXTRIE")
	return (FtCreateFieldOptionNosuffixtrie)(c)
}

func (c FtCreateFieldOptionSeparator) Indexempty() FtCreateFieldOptionIndexempty {
	c.cs.s = append(c.cs.s, "INDEXEMPTY")
	return (FtCreateFieldOptionIndexempty)(c)
}

func (c FtCreateFieldOptionSeparator) Indexmissing() FtCreateFieldOptionIndexmissing {
	c.cs.s = append(c.cs.s, "INDEXMISSING")
	return (FtCreateFieldOptionIndexmissing)(c)
}

func (c FtCreateFieldOptionSeparator) Sortable() FtCreateFieldOptionSortableSortable {
	c.cs.s = append(c.cs.s, "SORTABLE")
	return (FtCreateFieldOptionSortableSortable)(c)
}

func (c FtCreateFieldOptionSeparator) Noindex() FtCreateFieldOptionNoindex {
	c.cs.s = append(c.cs.s, "NOINDEX")
	return (FtCreateFieldOptionNoindex)(c)
}

func (c FtCreateFieldOptionSeparator) Nostem() FtCreateFieldOptionNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateFieldOptionNostem)(c)
}

func (c FtCreateFieldOptionSeparator) Phonetic(phonetic string) FtCreateFieldOptionPhonetic {
	c.cs.s = append(c.cs.s, "PHONETIC", phonetic)
	return (FtCreateFieldOptionPhonetic)(c)
}

func (c FtCreateFieldOptionSeparator) Weight(weight float64) FtCreateFieldOptionWeight {
	c.cs.s = append(c.cs.s, "WEIGHT", strconv.FormatFloat(weight, 'f', -1, 64))
	return (FtCreateFieldOptionWeight)(c)
}

func (c FtCreateFieldOptionSeparator) Separator(separator string) FtCreateFieldOptionSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return c
}

func (c FtCreateFieldOptionSeparator) FieldName(fieldName string) FtCreateFieldFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtCreateFieldFieldName)(c)
}

func (c FtCreateFieldOptionSeparator) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCreateFieldOptionSortableSortable Incomplete

func (c FtCreateFieldOptionSortableSortable) Unf() FtCreateFieldOptionSortableUnf {
	c.cs.s = append(c.cs.s, "UNF")
	return (FtCreateFieldOptionSortableUnf)(c)
}

func (c FtCreateFieldOptionSortableSortable) Noindex() FtCreateFieldOptionNoindex {
	c.cs.s = append(c.cs.s, "NOINDEX")
	return (FtCreateFieldOptionNoindex)(c)
}

func (c FtCreateFieldOptionSortableSortable) Nostem() FtCreateFieldOptionNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateFieldOptionNostem)(c)
}

func (c FtCreateFieldOptionSortableSortable) Phonetic(phonetic string) FtCreateFieldOptionPhonetic {
	c.cs.s = append(c.cs.s, "PHONETIC", phonetic)
	return (FtCreateFieldOptionPhonetic)(c)
}

func (c FtCreateFieldOptionSortableSortable) Weight(weight float64) FtCreateFieldOptionWeight {
	c.cs.s = append(c.cs.s, "WEIGHT", strconv.FormatFloat(weight, 'f', -1, 64))
	return (FtCreateFieldOptionWeight)(c)
}

func (c FtCreateFieldOptionSortableSortable) Separator(separator string) FtCreateFieldOptionSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtCreateFieldOptionSeparator)(c)
}

func (c FtCreateFieldOptionSortableSortable) Casesensitive() FtCreateFieldOptionCasesensitive {
	c.cs.s = append(c.cs.s, "CASESENSITIVE")
	return (FtCreateFieldOptionCasesensitive)(c)
}

func (c FtCreateFieldOptionSortableSortable) Withsuffixtrie() FtCreateFieldOptionWithsuffixtrie {
	c.cs.s = append(c.cs.s, "WITHSUFFIXTRIE")
	return (FtCreateFieldOptionWithsuffixtrie)(c)
}

func (c FtCreateFieldOptionSortableSortable) Nosuffixtrie() FtCreateFieldOptionNosuffixtrie {
	c.cs.s = append(c.cs.s, "NOSUFFIXTRIE")
	return (FtCreateFieldOptionNosuffixtrie)(c)
}

func (c FtCreateFieldOptionSortableSortable) Indexempty() FtCreateFieldOptionIndexempty {
	c.cs.s = append(c.cs.s, "INDEXEMPTY")
	return (FtCreateFieldOptionIndexempty)(c)
}

func (c FtCreateFieldOptionSortableSortable) Indexmissing() FtCreateFieldOptionIndexmissing {
	c.cs.s = append(c.cs.s, "INDEXMISSING")
	return (FtCreateFieldOptionIndexmissing)(c)
}

func (c FtCreateFieldOptionSortableSortable) Sortable() FtCreateFieldOptionSortableSortable {
	c.cs.s = append(c.cs.s, "SORTABLE")
	return c
}

func (c FtCreateFieldOptionSortableSortable) FieldName(fieldName string) FtCreateFieldFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtCreateFieldFieldName)(c)
}

func (c FtCreateFieldOptionSortableSortable) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCreateFieldOptionSortableUnf Incomplete

func (c FtCreateFieldOptionSortableUnf) Noindex() FtCreateFieldOptionNoindex {
	c.cs.s = append(c.cs.s, "NOINDEX")
	return (FtCreateFieldOptionNoindex)(c)
}

func (c FtCreateFieldOptionSortableUnf) Nostem() FtCreateFieldOptionNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateFieldOptionNostem)(c)
}

func (c FtCreateFieldOptionSortableUnf) Phonetic(phonetic string) FtCreateFieldOptionPhonetic {
	c.cs.s = append(c.cs.s, "PHONETIC", phonetic)
	return (FtCreateFieldOptionPhonetic)(c)
}

func (c FtCreateFieldOptionSortableUnf) Weight(weight float64) FtCreateFieldOptionWeight {
	c.cs.s = append(c.cs.s, "WEIGHT", strconv.FormatFloat(weight, 'f', -1, 64))
	return (FtCreateFieldOptionWeight)(c)
}

func (c FtCreateFieldOptionSortableUnf) Separator(separator string) FtCreateFieldOptionSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtCreateFieldOptionSeparator)(c)
}

func (c FtCreateFieldOptionSortableUnf) Casesensitive() FtCreateFieldOptionCasesensitive {
	c.cs.s = append(c.cs.s, "CASESENSITIVE")
	return (FtCreateFieldOptionCasesensitive)(c)
}

func (c FtCreateFieldOptionSortableUnf) Withsuffixtrie() FtCreateFieldOptionWithsuffixtrie {
	c.cs.s = append(c.cs.s, "WITHSUFFIXTRIE")
	return (FtCreateFieldOptionWithsuffixtrie)(c)
}

func (c FtCreateFieldOptionSortableUnf) Nosuffixtrie() FtCreateFieldOptionNosuffixtrie {
	c.cs.s = append(c.cs.s, "NOSUFFIXTRIE")
	return (FtCreateFieldOptionNosuffixtrie)(c)
}

func (c FtCreateFieldOptionSortableUnf) Indexempty() FtCreateFieldOptionIndexempty {
	c.cs.s = append(c.cs.s, "INDEXEMPTY")
	return (FtCreateFieldOptionIndexempty)(c)
}

func (c FtCreateFieldOptionSortableUnf) Indexmissing() FtCreateFieldOptionIndexmissing {
	c.cs.s = append(c.cs.s, "INDEXMISSING")
	return (FtCreateFieldOptionIndexmissing)(c)
}

func (c FtCreateFieldOptionSortableUnf) Sortable() FtCreateFieldOptionSortableSortable {
	c.cs.s = append(c.cs.s, "SORTABLE")
	return (FtCreateFieldOptionSortableSortable)(c)
}

func (c FtCreateFieldOptionSortableUnf) FieldName(fieldName string) FtCreateFieldFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtCreateFieldFieldName)(c)
}

func (c FtCreateFieldOptionSortableUnf) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCreateFieldOptionWeight Incomplete

func (c FtCreateFieldOptionWeight) Separator(separator string) FtCreateFieldOptionSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtCreateFieldOptionSeparator)(c)
}

func (c FtCreateFieldOptionWeight) Casesensitive() FtCreateFieldOptionCasesensitive {
	c.cs.s = append(c.cs.s, "CASESENSITIVE")
	return (FtCreateFieldOptionCasesensitive)(c)
}

func (c FtCreateFieldOptionWeight) Withsuffixtrie() FtCreateFieldOptionWithsuffixtrie {
	c.cs.s = append(c.cs.s, "WITHSUFFIXTRIE")
	return (FtCreateFieldOptionWithsuffixtrie)(c)
}

func (c FtCreateFieldOptionWeight) Nosuffixtrie() FtCreateFieldOptionNosuffixtrie {
	c.cs.s = append(c.cs.s, "NOSUFFIXTRIE")
	return (FtCreateFieldOptionNosuffixtrie)(c)
}

func (c FtCreateFieldOptionWeight) Indexempty() FtCreateFieldOptionIndexempty {
	c.cs.s = append(c.cs.s, "INDEXEMPTY")
	return (FtCreateFieldOptionIndexempty)(c)
}

func (c FtCreateFieldOptionWeight) Indexmissing() FtCreateFieldOptionIndexmissing {
	c.cs.s = append(c.cs.s, "INDEXMISSING")
	return (FtCreateFieldOptionIndexmissing)(c)
}

func (c FtCreateFieldOptionWeight) Sortable() FtCreateFieldOptionSortableSortable {
	c.cs.s = append(c.cs.s, "SORTABLE")
	return (FtCreateFieldOptionSortableSortable)(c)
}

func (c FtCreateFieldOptionWeight) Noindex() FtCreateFieldOptionNoindex {
	c.cs.s = append(c.cs.s, "NOINDEX")
	return (FtCreateFieldOptionNoindex)(c)
}

func (c FtCreateFieldOptionWeight) Nostem() FtCreateFieldOptionNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateFieldOptionNostem)(c)
}

func (c FtCreateFieldOptionWeight) Phonetic(phonetic string) FtCreateFieldOptionPhonetic {
	c.cs.s = append(c.cs.s, "PHONETIC", phonetic)
	return (FtCreateFieldOptionPhonetic)(c)
}

func (c FtCreateFieldOptionWeight) Weight(weight float64) FtCreateFieldOptionWeight {
	c.cs.s = append(c.cs.s, "WEIGHT", strconv.FormatFloat(weight, 'f', -1, 64))
	return c
}

func (c FtCreateFieldOptionWeight) FieldName(fieldName string) FtCreateFieldFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtCreateFieldFieldName)(c)
}

func (c FtCreateFieldOptionWeight) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCreateFieldOptionWithsuffixtrie Incomplete

func (c FtCreateFieldOptionWithsuffixtrie) Nosuffixtrie() FtCreateFieldOptionNosuffixtrie {
	c.cs.s = append(c.cs.s, "NOSUFFIXTRIE")
	return (FtCreateFieldOptionNosuffixtrie)(c)
}

func (c FtCreateFieldOptionWithsuffixtrie) Indexempty() FtCreateFieldOptionIndexempty {
	c.cs.s = append(c.cs.s, "INDEXEMPTY")
	return (FtCreateFieldOptionIndexempty)(c)
}

func (c FtCreateFieldOptionWithsuffixtrie) Indexmissing() FtCreateFieldOptionIndexmissing {
	c.cs.s = append(c.cs.s, "INDEXMISSING")
	return (FtCreateFieldOptionIndexmissing)(c)
}

func (c FtCreateFieldOptionWithsuffixtrie) Sortable() FtCreateFieldOptionSortableSortable {
	c.cs.s = append(c.cs.s, "SORTABLE")
	return (FtCreateFieldOptionSortableSortable)(c)
}

func (c FtCreateFieldOptionWithsuffixtrie) Noindex() FtCreateFieldOptionNoindex {
	c.cs.s = append(c.cs.s, "NOINDEX")
	return (FtCreateFieldOptionNoindex)(c)
}

func (c FtCreateFieldOptionWithsuffixtrie) Nostem() FtCreateFieldOptionNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateFieldOptionNostem)(c)
}

func (c FtCreateFieldOptionWithsuffixtrie) Phonetic(phonetic string) FtCreateFieldOptionPhonetic {
	c.cs.s = append(c.cs.s, "PHONETIC", phonetic)
	return (FtCreateFieldOptionPhonetic)(c)
}

func (c FtCreateFieldOptionWithsuffixtrie) Weight(weight float64) FtCreateFieldOptionWeight {
	c.cs.s = append(c.cs.s, "WEIGHT", strconv.FormatFloat(weight, 'f', -1, 64))
	return (FtCreateFieldOptionWeight)(c)
}

func (c FtCreateFieldOptionWithsuffixtrie) Separator(separator string) FtCreateFieldOptionSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtCreateFieldOptionSeparator)(c)
}

func (c FtCreateFieldOptionWithsuffixtrie) Casesensitive() FtCreateFieldOptionCasesensitive {
	c.cs.s = append(c.cs.s, "CASESENSITIVE")
	return (FtCreateFieldOptionCasesensitive)(c)
}

func (c FtCreateFieldOptionWithsuffixtrie) Withsuffixtrie() FtCreateFieldOptionWithsuffixtrie {
	c.cs.s = append(c.cs.s, "WITHSUFFIXTRIE")
	return c
}

func (c FtCreateFieldOptionWithsuffixtrie) FieldName(fieldName string) FtCreateFieldFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtCreateFieldFieldName)(c)
}

func (c FtCreateFieldOptionWithsuffixtrie) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCreateFilter Incomplete

func (c FtCreateFilter) Language(defaultLang string) FtCreateLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", defaultLang)
	return (FtCreateLanguage)(c)
}

func (c FtCreateFilter) LanguageField(langAttribute string) FtCreateLanguageField {
	c.cs.s = append(c.cs.s, "LANGUAGE_FIELD", langAttribute)
	return (FtCreateLanguageField)(c)
}

func (c FtCreateFilter) Score(defaultScore float64) FtCreateScore {
	c.cs.s = append(c.cs.s, "SCORE", strconv.FormatFloat(defaultScore, 'f', -1, 64))
	return (FtCreateScore)(c)
}

func (c FtCreateFilter) ScoreField(scoreAttribute string) FtCreateScoreField {
	c.cs.s = append(c.cs.s, "SCORE_FIELD", scoreAttribute)
	return (FtCreateScoreField)(c)
}

func (c FtCreateFilter) PayloadField(payloadAttribute string) FtCreatePayloadField {
	c.cs.s = append(c.cs.s, "PAYLOAD_FIELD", payloadAttribute)
	return (FtCreatePayloadField)(c)
}

func (c FtCreateFilter) Maxtextfields() FtCreateMaxtextfields {
	c.cs.s = append(c.cs.s, "MAXTEXTFIELDS")
	return (FtCreateMaxtextfields)(c)
}

func (c FtCreateFilter) Temporary(seconds float64) FtCreateTemporary {
	c.cs.s = append(c.cs.s, "TEMPORARY", strconv.FormatFloat(seconds, 'f', -1, 64))
	return (FtCreateTemporary)(c)
}

func (c FtCreateFilter) Nooffsets() FtCreateNooffsets {
	c.cs.s = append(c.cs.s, "NOOFFSETS")
	return (FtCreateNooffsets)(c)
}

func (c FtCreateFilter) Withoffsets() FtCreateNooffsetsWithoffsets {
	c.cs.s = append(c.cs.s, "WITHOFFSETS")
	return (FtCreateNooffsetsWithoffsets)(c)
}

func (c FtCreateFilter) Punctuation(punctuation string) FtCreatePunctuation {
	c.cs.s = append(c.cs.s, "PUNCTUATION", punctuation)
	return (FtCreatePunctuation)(c)
}

func (c FtCreateFilter) Minstemsize(minstemsize int64) FtCreateMinstemsize {
	c.cs.s = append(c.cs.s, "MINSTEMSIZE", strconv.FormatInt(minstemsize, 10))
	return (FtCreateMinstemsize)(c)
}

func (c FtCreateFilter) Nostem() FtCreateNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateNostem)(c)
}

func (c FtCreateFilter) Nohl() FtCreateNohl {
	c.cs.s = append(c.cs.s, "NOHL")
	return (FtCreateNohl)(c)
}

func (c FtCreateFilter) Nofields() FtCreateNofields {
	c.cs.s = append(c.cs.s, "NOFIELDS")
	return (FtCreateNofields)(c)
}

func (c FtCreateFilter) Nofreqs() FtCreateNofreqs {
	c.cs.s = append(c.cs.s, "NOFREQS")
	return (FtCreateNofreqs)(c)
}

func (c FtCreateFilter) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreateFilter) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreateFilter) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateFilter) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateIndex Incomplete

func (c FtCreateIndex) OnHash() FtCreateOnHash {
	c.cs.s = append(c.cs.s, "ON", "HASH")
	return (FtCreateOnHash)(c)
}

func (c FtCreateIndex) OnJson() FtCreateOnJson {
	c.cs.s = append(c.cs.s, "ON", "JSON")
	return (FtCreateOnJson)(c)
}

func (c FtCreateIndex) Prefix(count int64) FtCreatePrefixCount {
	c.cs.s = append(c.cs.s, "PREFIX", strconv.FormatInt(count, 10))
	return (FtCreatePrefixCount)(c)
}

func (c FtCreateIndex) Filter(filter string) FtCreateFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtCreateFilter)(c)
}

func (c FtCreateIndex) Language(defaultLang string) FtCreateLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", defaultLang)
	return (FtCreateLanguage)(c)
}

func (c FtCreateIndex) LanguageField(langAttribute string) FtCreateLanguageField {
	c.cs.s = append(c.cs.s, "LANGUAGE_FIELD", langAttribute)
	return (FtCreateLanguageField)(c)
}

func (c FtCreateIndex) Score(defaultScore float64) FtCreateScore {
	c.cs.s = append(c.cs.s, "SCORE", strconv.FormatFloat(defaultScore, 'f', -1, 64))
	return (FtCreateScore)(c)
}

func (c FtCreateIndex) ScoreField(scoreAttribute string) FtCreateScoreField {
	c.cs.s = append(c.cs.s, "SCORE_FIELD", scoreAttribute)
	return (FtCreateScoreField)(c)
}

func (c FtCreateIndex) PayloadField(payloadAttribute string) FtCreatePayloadField {
	c.cs.s = append(c.cs.s, "PAYLOAD_FIELD", payloadAttribute)
	return (FtCreatePayloadField)(c)
}

func (c FtCreateIndex) Maxtextfields() FtCreateMaxtextfields {
	c.cs.s = append(c.cs.s, "MAXTEXTFIELDS")
	return (FtCreateMaxtextfields)(c)
}

func (c FtCreateIndex) Temporary(seconds float64) FtCreateTemporary {
	c.cs.s = append(c.cs.s, "TEMPORARY", strconv.FormatFloat(seconds, 'f', -1, 64))
	return (FtCreateTemporary)(c)
}

func (c FtCreateIndex) Nooffsets() FtCreateNooffsets {
	c.cs.s = append(c.cs.s, "NOOFFSETS")
	return (FtCreateNooffsets)(c)
}

func (c FtCreateIndex) Withoffsets() FtCreateNooffsetsWithoffsets {
	c.cs.s = append(c.cs.s, "WITHOFFSETS")
	return (FtCreateNooffsetsWithoffsets)(c)
}

func (c FtCreateIndex) Punctuation(punctuation string) FtCreatePunctuation {
	c.cs.s = append(c.cs.s, "PUNCTUATION", punctuation)
	return (FtCreatePunctuation)(c)
}

func (c FtCreateIndex) Minstemsize(minstemsize int64) FtCreateMinstemsize {
	c.cs.s = append(c.cs.s, "MINSTEMSIZE", strconv.FormatInt(minstemsize, 10))
	return (FtCreateMinstemsize)(c)
}

func (c FtCreateIndex) Nostem() FtCreateNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateNostem)(c)
}

func (c FtCreateIndex) Nohl() FtCreateNohl {
	c.cs.s = append(c.cs.s, "NOHL")
	return (FtCreateNohl)(c)
}

func (c FtCreateIndex) Nofields() FtCreateNofields {
	c.cs.s = append(c.cs.s, "NOFIELDS")
	return (FtCreateNofields)(c)
}

func (c FtCreateIndex) Nofreqs() FtCreateNofreqs {
	c.cs.s = append(c.cs.s, "NOFREQS")
	return (FtCreateNofreqs)(c)
}

func (c FtCreateIndex) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreateIndex) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreateIndex) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateIndex) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateLanguage Incomplete

func (c FtCreateLanguage) LanguageField(langAttribute string) FtCreateLanguageField {
	c.cs.s = append(c.cs.s, "LANGUAGE_FIELD", langAttribute)
	return (FtCreateLanguageField)(c)
}

func (c FtCreateLanguage) Score(defaultScore float64) FtCreateScore {
	c.cs.s = append(c.cs.s, "SCORE", strconv.FormatFloat(defaultScore, 'f', -1, 64))
	return (FtCreateScore)(c)
}

func (c FtCreateLanguage) ScoreField(scoreAttribute string) FtCreateScoreField {
	c.cs.s = append(c.cs.s, "SCORE_FIELD", scoreAttribute)
	return (FtCreateScoreField)(c)
}

func (c FtCreateLanguage) PayloadField(payloadAttribute string) FtCreatePayloadField {
	c.cs.s = append(c.cs.s, "PAYLOAD_FIELD", payloadAttribute)
	return (FtCreatePayloadField)(c)
}

func (c FtCreateLanguage) Maxtextfields() FtCreateMaxtextfields {
	c.cs.s = append(c.cs.s, "MAXTEXTFIELDS")
	return (FtCreateMaxtextfields)(c)
}

func (c FtCreateLanguage) Temporary(seconds float64) FtCreateTemporary {
	c.cs.s = append(c.cs.s, "TEMPORARY", strconv.FormatFloat(seconds, 'f', -1, 64))
	return (FtCreateTemporary)(c)
}

func (c FtCreateLanguage) Nooffsets() FtCreateNooffsets {
	c.cs.s = append(c.cs.s, "NOOFFSETS")
	return (FtCreateNooffsets)(c)
}

func (c FtCreateLanguage) Withoffsets() FtCreateNooffsetsWithoffsets {
	c.cs.s = append(c.cs.s, "WITHOFFSETS")
	return (FtCreateNooffsetsWithoffsets)(c)
}

func (c FtCreateLanguage) Punctuation(punctuation string) FtCreatePunctuation {
	c.cs.s = append(c.cs.s, "PUNCTUATION", punctuation)
	return (FtCreatePunctuation)(c)
}

func (c FtCreateLanguage) Minstemsize(minstemsize int64) FtCreateMinstemsize {
	c.cs.s = append(c.cs.s, "MINSTEMSIZE", strconv.FormatInt(minstemsize, 10))
	return (FtCreateMinstemsize)(c)
}

func (c FtCreateLanguage) Nostem() FtCreateNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateNostem)(c)
}

func (c FtCreateLanguage) Nohl() FtCreateNohl {
	c.cs.s = append(c.cs.s, "NOHL")
	return (FtCreateNohl)(c)
}

func (c FtCreateLanguage) Nofields() FtCreateNofields {
	c.cs.s = append(c.cs.s, "NOFIELDS")
	return (FtCreateNofields)(c)
}

func (c FtCreateLanguage) Nofreqs() FtCreateNofreqs {
	c.cs.s = append(c.cs.s, "NOFREQS")
	return (FtCreateNofreqs)(c)
}

func (c FtCreateLanguage) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreateLanguage) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreateLanguage) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateLanguage) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateLanguageField Incomplete

func (c FtCreateLanguageField) Score(defaultScore float64) FtCreateScore {
	c.cs.s = append(c.cs.s, "SCORE", strconv.FormatFloat(defaultScore, 'f', -1, 64))
	return (FtCreateScore)(c)
}

func (c FtCreateLanguageField) ScoreField(scoreAttribute string) FtCreateScoreField {
	c.cs.s = append(c.cs.s, "SCORE_FIELD", scoreAttribute)
	return (FtCreateScoreField)(c)
}

func (c FtCreateLanguageField) PayloadField(payloadAttribute string) FtCreatePayloadField {
	c.cs.s = append(c.cs.s, "PAYLOAD_FIELD", payloadAttribute)
	return (FtCreatePayloadField)(c)
}

func (c FtCreateLanguageField) Maxtextfields() FtCreateMaxtextfields {
	c.cs.s = append(c.cs.s, "MAXTEXTFIELDS")
	return (FtCreateMaxtextfields)(c)
}

func (c FtCreateLanguageField) Temporary(seconds float64) FtCreateTemporary {
	c.cs.s = append(c.cs.s, "TEMPORARY", strconv.FormatFloat(seconds, 'f', -1, 64))
	return (FtCreateTemporary)(c)
}

func (c FtCreateLanguageField) Nooffsets() FtCreateNooffsets {
	c.cs.s = append(c.cs.s, "NOOFFSETS")
	return (FtCreateNooffsets)(c)
}

func (c FtCreateLanguageField) Withoffsets() FtCreateNooffsetsWithoffsets {
	c.cs.s = append(c.cs.s, "WITHOFFSETS")
	return (FtCreateNooffsetsWithoffsets)(c)
}

func (c FtCreateLanguageField) Punctuation(punctuation string) FtCreatePunctuation {
	c.cs.s = append(c.cs.s, "PUNCTUATION", punctuation)
	return (FtCreatePunctuation)(c)
}

func (c FtCreateLanguageField) Minstemsize(minstemsize int64) FtCreateMinstemsize {
	c.cs.s = append(c.cs.s, "MINSTEMSIZE", strconv.FormatInt(minstemsize, 10))
	return (FtCreateMinstemsize)(c)
}

func (c FtCreateLanguageField) Nostem() FtCreateNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateNostem)(c)
}

func (c FtCreateLanguageField) Nohl() FtCreateNohl {
	c.cs.s = append(c.cs.s, "NOHL")
	return (FtCreateNohl)(c)
}

func (c FtCreateLanguageField) Nofields() FtCreateNofields {
	c.cs.s = append(c.cs.s, "NOFIELDS")
	return (FtCreateNofields)(c)
}

func (c FtCreateLanguageField) Nofreqs() FtCreateNofreqs {
	c.cs.s = append(c.cs.s, "NOFREQS")
	return (FtCreateNofreqs)(c)
}

func (c FtCreateLanguageField) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreateLanguageField) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreateLanguageField) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateLanguageField) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateMaxtextfields Incomplete

func (c FtCreateMaxtextfields) Temporary(seconds float64) FtCreateTemporary {
	c.cs.s = append(c.cs.s, "TEMPORARY", strconv.FormatFloat(seconds, 'f', -1, 64))
	return (FtCreateTemporary)(c)
}

func (c FtCreateMaxtextfields) Nooffsets() FtCreateNooffsets {
	c.cs.s = append(c.cs.s, "NOOFFSETS")
	return (FtCreateNooffsets)(c)
}

func (c FtCreateMaxtextfields) Withoffsets() FtCreateNooffsetsWithoffsets {
	c.cs.s = append(c.cs.s, "WITHOFFSETS")
	return (FtCreateNooffsetsWithoffsets)(c)
}

func (c FtCreateMaxtextfields) Punctuation(punctuation string) FtCreatePunctuation {
	c.cs.s = append(c.cs.s, "PUNCTUATION", punctuation)
	return (FtCreatePunctuation)(c)
}

func (c FtCreateMaxtextfields) Minstemsize(minstemsize int64) FtCreateMinstemsize {
	c.cs.s = append(c.cs.s, "MINSTEMSIZE", strconv.FormatInt(minstemsize, 10))
	return (FtCreateMinstemsize)(c)
}

func (c FtCreateMaxtextfields) Nostem() FtCreateNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateNostem)(c)
}

func (c FtCreateMaxtextfields) Nohl() FtCreateNohl {
	c.cs.s = append(c.cs.s, "NOHL")
	return (FtCreateNohl)(c)
}

func (c FtCreateMaxtextfields) Nofields() FtCreateNofields {
	c.cs.s = append(c.cs.s, "NOFIELDS")
	return (FtCreateNofields)(c)
}

func (c FtCreateMaxtextfields) Nofreqs() FtCreateNofreqs {
	c.cs.s = append(c.cs.s, "NOFREQS")
	return (FtCreateNofreqs)(c)
}

func (c FtCreateMaxtextfields) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreateMaxtextfields) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreateMaxtextfields) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateMaxtextfields) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateMinstemsize Incomplete

func (c FtCreateMinstemsize) Nostem() FtCreateNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateNostem)(c)
}

func (c FtCreateMinstemsize) Nohl() FtCreateNohl {
	c.cs.s = append(c.cs.s, "NOHL")
	return (FtCreateNohl)(c)
}

func (c FtCreateMinstemsize) Nofields() FtCreateNofields {
	c.cs.s = append(c.cs.s, "NOFIELDS")
	return (FtCreateNofields)(c)
}

func (c FtCreateMinstemsize) Nofreqs() FtCreateNofreqs {
	c.cs.s = append(c.cs.s, "NOFREQS")
	return (FtCreateNofreqs)(c)
}

func (c FtCreateMinstemsize) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreateMinstemsize) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreateMinstemsize) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateMinstemsize) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateNofields Incomplete

func (c FtCreateNofields) Nofreqs() FtCreateNofreqs {
	c.cs.s = append(c.cs.s, "NOFREQS")
	return (FtCreateNofreqs)(c)
}

func (c FtCreateNofields) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreateNofields) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreateNofields) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateNofields) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateNofreqs Incomplete

func (c FtCreateNofreqs) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreateNofreqs) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreateNofreqs) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateNofreqs) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateNohl Incomplete

func (c FtCreateNohl) Nofields() FtCreateNofields {
	c.cs.s = append(c.cs.s, "NOFIELDS")
	return (FtCreateNofields)(c)
}

func (c FtCreateNohl) Nofreqs() FtCreateNofreqs {
	c.cs.s = append(c.cs.s, "NOFREQS")
	return (FtCreateNofreqs)(c)
}

func (c FtCreateNohl) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreateNohl) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreateNohl) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateNohl) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateNooffsets Incomplete

func (c FtCreateNooffsets) Punctuation(punctuation string) FtCreatePunctuation {
	c.cs.s = append(c.cs.s, "PUNCTUATION", punctuation)
	return (FtCreatePunctuation)(c)
}

func (c FtCreateNooffsets) Minstemsize(minstemsize int64) FtCreateMinstemsize {
	c.cs.s = append(c.cs.s, "MINSTEMSIZE", strconv.FormatInt(minstemsize, 10))
	return (FtCreateMinstemsize)(c)
}

func (c FtCreateNooffsets) Nostem() FtCreateNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateNostem)(c)
}

func (c FtCreateNooffsets) Nohl() FtCreateNohl {
	c.cs.s = append(c.cs.s, "NOHL")
	return (FtCreateNohl)(c)
}

func (c FtCreateNooffsets) Nofields() FtCreateNofields {
	c.cs.s = append(c.cs.s, "NOFIELDS")
	return (FtCreateNofields)(c)
}

func (c FtCreateNooffsets) Nofreqs() FtCreateNofreqs {
	c.cs.s = append(c.cs.s, "NOFREQS")
	return (FtCreateNofreqs)(c)
}

func (c FtCreateNooffsets) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreateNooffsets) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreateNooffsets) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateNooffsets) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateNooffsetsWithoffsets Incomplete

func (c FtCreateNooffsetsWithoffsets) Punctuation(punctuation string) FtCreatePunctuation {
	c.cs.s = append(c.cs.s, "PUNCTUATION", punctuation)
	return (FtCreatePunctuation)(c)
}

func (c FtCreateNooffsetsWithoffsets) Minstemsize(minstemsize int64) FtCreateMinstemsize {
	c.cs.s = append(c.cs.s, "MINSTEMSIZE", strconv.FormatInt(minstemsize, 10))
	return (FtCreateMinstemsize)(c)
}

func (c FtCreateNooffsetsWithoffsets) Nostem() FtCreateNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateNostem)(c)
}

func (c FtCreateNooffsetsWithoffsets) Nohl() FtCreateNohl {
	c.cs.s = append(c.cs.s, "NOHL")
	return (FtCreateNohl)(c)
}

func (c FtCreateNooffsetsWithoffsets) Nofields() FtCreateNofields {
	c.cs.s = append(c.cs.s, "NOFIELDS")
	return (FtCreateNofields)(c)
}

func (c FtCreateNooffsetsWithoffsets) Nofreqs() FtCreateNofreqs {
	c.cs.s = append(c.cs.s, "NOFREQS")
	return (FtCreateNofreqs)(c)
}

func (c FtCreateNooffsetsWithoffsets) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreateNooffsetsWithoffsets) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreateNooffsetsWithoffsets) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateNooffsetsWithoffsets) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateNostem Incomplete

func (c FtCreateNostem) Nohl() FtCreateNohl {
	c.cs.s = append(c.cs.s, "NOHL")
	return (FtCreateNohl)(c)
}

func (c FtCreateNostem) Nofields() FtCreateNofields {
	c.cs.s = append(c.cs.s, "NOFIELDS")
	return (FtCreateNofields)(c)
}

func (c FtCreateNostem) Nofreqs() FtCreateNofreqs {
	c.cs.s = append(c.cs.s, "NOFREQS")
	return (FtCreateNofreqs)(c)
}

func (c FtCreateNostem) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreateNostem) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreateNostem) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateNostem) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateNostopwords Incomplete

func (c FtCreateNostopwords) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreateNostopwords) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateNostopwords) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateOnHash Incomplete

func (c FtCreateOnHash) Prefix(count int64) FtCreatePrefixCount {
	c.cs.s = append(c.cs.s, "PREFIX", strconv.FormatInt(count, 10))
	return (FtCreatePrefixCount)(c)
}

func (c FtCreateOnHash) Filter(filter string) FtCreateFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtCreateFilter)(c)
}

func (c FtCreateOnHash) Language(defaultLang string) FtCreateLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", defaultLang)
	return (FtCreateLanguage)(c)
}

func (c FtCreateOnHash) LanguageField(langAttribute string) FtCreateLanguageField {
	c.cs.s = append(c.cs.s, "LANGUAGE_FIELD", langAttribute)
	return (FtCreateLanguageField)(c)
}

func (c FtCreateOnHash) Score(defaultScore float64) FtCreateScore {
	c.cs.s = append(c.cs.s, "SCORE", strconv.FormatFloat(defaultScore, 'f', -1, 64))
	return (FtCreateScore)(c)
}

func (c FtCreateOnHash) ScoreField(scoreAttribute string) FtCreateScoreField {
	c.cs.s = append(c.cs.s, "SCORE_FIELD", scoreAttribute)
	return (FtCreateScoreField)(c)
}

func (c FtCreateOnHash) PayloadField(payloadAttribute string) FtCreatePayloadField {
	c.cs.s = append(c.cs.s, "PAYLOAD_FIELD", payloadAttribute)
	return (FtCreatePayloadField)(c)
}

func (c FtCreateOnHash) Maxtextfields() FtCreateMaxtextfields {
	c.cs.s = append(c.cs.s, "MAXTEXTFIELDS")
	return (FtCreateMaxtextfields)(c)
}

func (c FtCreateOnHash) Temporary(seconds float64) FtCreateTemporary {
	c.cs.s = append(c.cs.s, "TEMPORARY", strconv.FormatFloat(seconds, 'f', -1, 64))
	return (FtCreateTemporary)(c)
}

func (c FtCreateOnHash) Nooffsets() FtCreateNooffsets {
	c.cs.s = append(c.cs.s, "NOOFFSETS")
	return (FtCreateNooffsets)(c)
}

func (c FtCreateOnHash) Withoffsets() FtCreateNooffsetsWithoffsets {
	c.cs.s = append(c.cs.s, "WITHOFFSETS")
	return (FtCreateNooffsetsWithoffsets)(c)
}

func (c FtCreateOnHash) Punctuation(punctuation string) FtCreatePunctuation {
	c.cs.s = append(c.cs.s, "PUNCTUATION", punctuation)
	return (FtCreatePunctuation)(c)
}

func (c FtCreateOnHash) Minstemsize(minstemsize int64) FtCreateMinstemsize {
	c.cs.s = append(c.cs.s, "MINSTEMSIZE", strconv.FormatInt(minstemsize, 10))
	return (FtCreateMinstemsize)(c)
}

func (c FtCreateOnHash) Nostem() FtCreateNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateNostem)(c)
}

func (c FtCreateOnHash) Nohl() FtCreateNohl {
	c.cs.s = append(c.cs.s, "NOHL")
	return (FtCreateNohl)(c)
}

func (c FtCreateOnHash) Nofields() FtCreateNofields {
	c.cs.s = append(c.cs.s, "NOFIELDS")
	return (FtCreateNofields)(c)
}

func (c FtCreateOnHash) Nofreqs() FtCreateNofreqs {
	c.cs.s = append(c.cs.s, "NOFREQS")
	return (FtCreateNofreqs)(c)
}

func (c FtCreateOnHash) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreateOnHash) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreateOnHash) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateOnHash) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateOnJson Incomplete

func (c FtCreateOnJson) Prefix(count int64) FtCreatePrefixCount {
	c.cs.s = append(c.cs.s, "PREFIX", strconv.FormatInt(count, 10))
	return (FtCreatePrefixCount)(c)
}

func (c FtCreateOnJson) Filter(filter string) FtCreateFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtCreateFilter)(c)
}

func (c FtCreateOnJson) Language(defaultLang string) FtCreateLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", defaultLang)
	return (FtCreateLanguage)(c)
}

func (c FtCreateOnJson) LanguageField(langAttribute string) FtCreateLanguageField {
	c.cs.s = append(c.cs.s, "LANGUAGE_FIELD", langAttribute)
	return (FtCreateLanguageField)(c)
}

func (c FtCreateOnJson) Score(defaultScore float64) FtCreateScore {
	c.cs.s = append(c.cs.s, "SCORE", strconv.FormatFloat(defaultScore, 'f', -1, 64))
	return (FtCreateScore)(c)
}

func (c FtCreateOnJson) ScoreField(scoreAttribute string) FtCreateScoreField {
	c.cs.s = append(c.cs.s, "SCORE_FIELD", scoreAttribute)
	return (FtCreateScoreField)(c)
}

func (c FtCreateOnJson) PayloadField(payloadAttribute string) FtCreatePayloadField {
	c.cs.s = append(c.cs.s, "PAYLOAD_FIELD", payloadAttribute)
	return (FtCreatePayloadField)(c)
}

func (c FtCreateOnJson) Maxtextfields() FtCreateMaxtextfields {
	c.cs.s = append(c.cs.s, "MAXTEXTFIELDS")
	return (FtCreateMaxtextfields)(c)
}

func (c FtCreateOnJson) Temporary(seconds float64) FtCreateTemporary {
	c.cs.s = append(c.cs.s, "TEMPORARY", strconv.FormatFloat(seconds, 'f', -1, 64))
	return (FtCreateTemporary)(c)
}

func (c FtCreateOnJson) Nooffsets() FtCreateNooffsets {
	c.cs.s = append(c.cs.s, "NOOFFSETS")
	return (FtCreateNooffsets)(c)
}

func (c FtCreateOnJson) Withoffsets() FtCreateNooffsetsWithoffsets {
	c.cs.s = append(c.cs.s, "WITHOFFSETS")
	return (FtCreateNooffsetsWithoffsets)(c)
}

func (c FtCreateOnJson) Punctuation(punctuation string) FtCreatePunctuation {
	c.cs.s = append(c.cs.s, "PUNCTUATION", punctuation)
	return (FtCreatePunctuation)(c)
}

func (c FtCreateOnJson) Minstemsize(minstemsize int64) FtCreateMinstemsize {
	c.cs.s = append(c.cs.s, "MINSTEMSIZE", strconv.FormatInt(minstemsize, 10))
	return (FtCreateMinstemsize)(c)
}

func (c FtCreateOnJson) Nostem() FtCreateNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateNostem)(c)
}

func (c FtCreateOnJson) Nohl() FtCreateNohl {
	c.cs.s = append(c.cs.s, "NOHL")
	return (FtCreateNohl)(c)
}

func (c FtCreateOnJson) Nofields() FtCreateNofields {
	c.cs.s = append(c.cs.s, "NOFIELDS")
	return (FtCreateNofields)(c)
}

func (c FtCreateOnJson) Nofreqs() FtCreateNofreqs {
	c.cs.s = append(c.cs.s, "NOFREQS")
	return (FtCreateNofreqs)(c)
}

func (c FtCreateOnJson) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreateOnJson) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreateOnJson) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateOnJson) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreatePayloadField Incomplete

func (c FtCreatePayloadField) Maxtextfields() FtCreateMaxtextfields {
	c.cs.s = append(c.cs.s, "MAXTEXTFIELDS")
	return (FtCreateMaxtextfields)(c)
}

func (c FtCreatePayloadField) Temporary(seconds float64) FtCreateTemporary {
	c.cs.s = append(c.cs.s, "TEMPORARY", strconv.FormatFloat(seconds, 'f', -1, 64))
	return (FtCreateTemporary)(c)
}

func (c FtCreatePayloadField) Nooffsets() FtCreateNooffsets {
	c.cs.s = append(c.cs.s, "NOOFFSETS")
	return (FtCreateNooffsets)(c)
}

func (c FtCreatePayloadField) Withoffsets() FtCreateNooffsetsWithoffsets {
	c.cs.s = append(c.cs.s, "WITHOFFSETS")
	return (FtCreateNooffsetsWithoffsets)(c)
}

func (c FtCreatePayloadField) Punctuation(punctuation string) FtCreatePunctuation {
	c.cs.s = append(c.cs.s, "PUNCTUATION", punctuation)
	return (FtCreatePunctuation)(c)
}

func (c FtCreatePayloadField) Minstemsize(minstemsize int64) FtCreateMinstemsize {
	c.cs.s = append(c.cs.s, "MINSTEMSIZE", strconv.FormatInt(minstemsize, 10))
	return (FtCreateMinstemsize)(c)
}

func (c FtCreatePayloadField) Nostem() FtCreateNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateNostem)(c)
}

func (c FtCreatePayloadField) Nohl() FtCreateNohl {
	c.cs.s = append(c.cs.s, "NOHL")
	return (FtCreateNohl)(c)
}

func (c FtCreatePayloadField) Nofields() FtCreateNofields {
	c.cs.s = append(c.cs.s, "NOFIELDS")
	return (FtCreateNofields)(c)
}

func (c FtCreatePayloadField) Nofreqs() FtCreateNofreqs {
	c.cs.s = append(c.cs.s, "NOFREQS")
	return (FtCreateNofreqs)(c)
}

func (c FtCreatePayloadField) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreatePayloadField) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreatePayloadField) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreatePayloadField) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreatePrefixCount Incomplete

func (c FtCreatePrefixCount) Prefix(prefix ...string) FtCreatePrefixPrefix {
	c.cs.s = append(c.cs.s, prefix...)
	return (FtCreatePrefixPrefix)(c)
}

type FtCreatePrefixPrefix Incomplete

func (c FtCreatePrefixPrefix) Prefix(prefix ...string) FtCreatePrefixPrefix {
	c.cs.s = append(c.cs.s, prefix...)
	return c
}

func (c FtCreatePrefixPrefix) Filter(filter string) FtCreateFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtCreateFilter)(c)
}

func (c FtCreatePrefixPrefix) Language(defaultLang string) FtCreateLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", defaultLang)
	return (FtCreateLanguage)(c)
}

func (c FtCreatePrefixPrefix) LanguageField(langAttribute string) FtCreateLanguageField {
	c.cs.s = append(c.cs.s, "LANGUAGE_FIELD", langAttribute)
	return (FtCreateLanguageField)(c)
}

func (c FtCreatePrefixPrefix) Score(defaultScore float64) FtCreateScore {
	c.cs.s = append(c.cs.s, "SCORE", strconv.FormatFloat(defaultScore, 'f', -1, 64))
	return (FtCreateScore)(c)
}

func (c FtCreatePrefixPrefix) ScoreField(scoreAttribute string) FtCreateScoreField {
	c.cs.s = append(c.cs.s, "SCORE_FIELD", scoreAttribute)
	return (FtCreateScoreField)(c)
}

func (c FtCreatePrefixPrefix) PayloadField(payloadAttribute string) FtCreatePayloadField {
	c.cs.s = append(c.cs.s, "PAYLOAD_FIELD", payloadAttribute)
	return (FtCreatePayloadField)(c)
}

func (c FtCreatePrefixPrefix) Maxtextfields() FtCreateMaxtextfields {
	c.cs.s = append(c.cs.s, "MAXTEXTFIELDS")
	return (FtCreateMaxtextfields)(c)
}

func (c FtCreatePrefixPrefix) Temporary(seconds float64) FtCreateTemporary {
	c.cs.s = append(c.cs.s, "TEMPORARY", strconv.FormatFloat(seconds, 'f', -1, 64))
	return (FtCreateTemporary)(c)
}

func (c FtCreatePrefixPrefix) Nooffsets() FtCreateNooffsets {
	c.cs.s = append(c.cs.s, "NOOFFSETS")
	return (FtCreateNooffsets)(c)
}

func (c FtCreatePrefixPrefix) Withoffsets() FtCreateNooffsetsWithoffsets {
	c.cs.s = append(c.cs.s, "WITHOFFSETS")
	return (FtCreateNooffsetsWithoffsets)(c)
}

func (c FtCreatePrefixPrefix) Punctuation(punctuation string) FtCreatePunctuation {
	c.cs.s = append(c.cs.s, "PUNCTUATION", punctuation)
	return (FtCreatePunctuation)(c)
}

func (c FtCreatePrefixPrefix) Minstemsize(minstemsize int64) FtCreateMinstemsize {
	c.cs.s = append(c.cs.s, "MINSTEMSIZE", strconv.FormatInt(minstemsize, 10))
	return (FtCreateMinstemsize)(c)
}

func (c FtCreatePrefixPrefix) Nostem() FtCreateNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateNostem)(c)
}

func (c FtCreatePrefixPrefix) Nohl() FtCreateNohl {
	c.cs.s = append(c.cs.s, "NOHL")
	return (FtCreateNohl)(c)
}

func (c FtCreatePrefixPrefix) Nofields() FtCreateNofields {
	c.cs.s = append(c.cs.s, "NOFIELDS")
	return (FtCreateNofields)(c)
}

func (c FtCreatePrefixPrefix) Nofreqs() FtCreateNofreqs {
	c.cs.s = append(c.cs.s, "NOFREQS")
	return (FtCreateNofreqs)(c)
}

func (c FtCreatePrefixPrefix) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreatePrefixPrefix) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreatePrefixPrefix) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreatePrefixPrefix) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreatePunctuation Incomplete

func (c FtCreatePunctuation) Minstemsize(minstemsize int64) FtCreateMinstemsize {
	c.cs.s = append(c.cs.s, "MINSTEMSIZE", strconv.FormatInt(minstemsize, 10))
	return (FtCreateMinstemsize)(c)
}

func (c FtCreatePunctuation) Nostem() FtCreateNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateNostem)(c)
}

func (c FtCreatePunctuation) Nohl() FtCreateNohl {
	c.cs.s = append(c.cs.s, "NOHL")
	return (FtCreateNohl)(c)
}

func (c FtCreatePunctuation) Nofields() FtCreateNofields {
	c.cs.s = append(c.cs.s, "NOFIELDS")
	return (FtCreateNofields)(c)
}

func (c FtCreatePunctuation) Nofreqs() FtCreateNofreqs {
	c.cs.s = append(c.cs.s, "NOFREQS")
	return (FtCreateNofreqs)(c)
}

func (c FtCreatePunctuation) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreatePunctuation) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreatePunctuation) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreatePunctuation) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateSchema Incomplete

func (c FtCreateSchema) FieldName(fieldName string) FtCreateFieldFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtCreateFieldFieldName)(c)
}

type FtCreateScore Incomplete

func (c FtCreateScore) ScoreField(scoreAttribute string) FtCreateScoreField {
	c.cs.s = append(c.cs.s, "SCORE_FIELD", scoreAttribute)
	return (FtCreateScoreField)(c)
}

func (c FtCreateScore) PayloadField(payloadAttribute string) FtCreatePayloadField {
	c.cs.s = append(c.cs.s, "PAYLOAD_FIELD", payloadAttribute)
	return (FtCreatePayloadField)(c)
}

func (c FtCreateScore) Maxtextfields() FtCreateMaxtextfields {
	c.cs.s = append(c.cs.s, "MAXTEXTFIELDS")
	return (FtCreateMaxtextfields)(c)
}

func (c FtCreateScore) Temporary(seconds float64) FtCreateTemporary {
	c.cs.s = append(c.cs.s, "TEMPORARY", strconv.FormatFloat(seconds, 'f', -1, 64))
	return (FtCreateTemporary)(c)
}

func (c FtCreateScore) Nooffsets() FtCreateNooffsets {
	c.cs.s = append(c.cs.s, "NOOFFSETS")
	return (FtCreateNooffsets)(c)
}

func (c FtCreateScore) Withoffsets() FtCreateNooffsetsWithoffsets {
	c.cs.s = append(c.cs.s, "WITHOFFSETS")
	return (FtCreateNooffsetsWithoffsets)(c)
}

func (c FtCreateScore) Punctuation(punctuation string) FtCreatePunctuation {
	c.cs.s = append(c.cs.s, "PUNCTUATION", punctuation)
	return (FtCreatePunctuation)(c)
}

func (c FtCreateScore) Minstemsize(minstemsize int64) FtCreateMinstemsize {
	c.cs.s = append(c.cs.s, "MINSTEMSIZE", strconv.FormatInt(minstemsize, 10))
	return (FtCreateMinstemsize)(c)
}

func (c FtCreateScore) Nostem() FtCreateNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateNostem)(c)
}

func (c FtCreateScore) Nohl() FtCreateNohl {
	c.cs.s = append(c.cs.s, "NOHL")
	return (FtCreateNohl)(c)
}

func (c FtCreateScore) Nofields() FtCreateNofields {
	c.cs.s = append(c.cs.s, "NOFIELDS")
	return (FtCreateNofields)(c)
}

func (c FtCreateScore) Nofreqs() FtCreateNofreqs {
	c.cs.s = append(c.cs.s, "NOFREQS")
	return (FtCreateNofreqs)(c)
}

func (c FtCreateScore) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreateScore) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreateScore) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateScore) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateScoreField Incomplete

func (c FtCreateScoreField) PayloadField(payloadAttribute string) FtCreatePayloadField {
	c.cs.s = append(c.cs.s, "PAYLOAD_FIELD", payloadAttribute)
	return (FtCreatePayloadField)(c)
}

func (c FtCreateScoreField) Maxtextfields() FtCreateMaxtextfields {
	c.cs.s = append(c.cs.s, "MAXTEXTFIELDS")
	return (FtCreateMaxtextfields)(c)
}

func (c FtCreateScoreField) Temporary(seconds float64) FtCreateTemporary {
	c.cs.s = append(c.cs.s, "TEMPORARY", strconv.FormatFloat(seconds, 'f', -1, 64))
	return (FtCreateTemporary)(c)
}

func (c FtCreateScoreField) Nooffsets() FtCreateNooffsets {
	c.cs.s = append(c.cs.s, "NOOFFSETS")
	return (FtCreateNooffsets)(c)
}

func (c FtCreateScoreField) Withoffsets() FtCreateNooffsetsWithoffsets {
	c.cs.s = append(c.cs.s, "WITHOFFSETS")
	return (FtCreateNooffsetsWithoffsets)(c)
}

func (c FtCreateScoreField) Punctuation(punctuation string) FtCreatePunctuation {
	c.cs.s = append(c.cs.s, "PUNCTUATION", punctuation)
	return (FtCreatePunctuation)(c)
}

func (c FtCreateScoreField) Minstemsize(minstemsize int64) FtCreateMinstemsize {
	c.cs.s = append(c.cs.s, "MINSTEMSIZE", strconv.FormatInt(minstemsize, 10))
	return (FtCreateMinstemsize)(c)
}

func (c FtCreateScoreField) Nostem() FtCreateNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateNostem)(c)
}

func (c FtCreateScoreField) Nohl() FtCreateNohl {
	c.cs.s = append(c.cs.s, "NOHL")
	return (FtCreateNohl)(c)
}

func (c FtCreateScoreField) Nofields() FtCreateNofields {
	c.cs.s = append(c.cs.s, "NOFIELDS")
	return (FtCreateNofields)(c)
}

func (c FtCreateScoreField) Nofreqs() FtCreateNofreqs {
	c.cs.s = append(c.cs.s, "NOFREQS")
	return (FtCreateNofreqs)(c)
}

func (c FtCreateScoreField) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreateScoreField) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreateScoreField) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateScoreField) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateSkipinitialscan Incomplete

func (c FtCreateSkipinitialscan) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateStopwordsStopword Incomplete

func (c FtCreateStopwordsStopword) Stopword(stopword ...string) FtCreateStopwordsStopword {
	c.cs.s = append(c.cs.s, stopword...)
	return c
}

func (c FtCreateStopwordsStopword) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateStopwordsStopword) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateStopwordsStopwords Incomplete

func (c FtCreateStopwordsStopwords) Stopword(stopword ...string) FtCreateStopwordsStopword {
	c.cs.s = append(c.cs.s, stopword...)
	return (FtCreateStopwordsStopword)(c)
}

func (c FtCreateStopwordsStopwords) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateStopwordsStopwords) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCreateTemporary Incomplete

func (c FtCreateTemporary) Nooffsets() FtCreateNooffsets {
	c.cs.s = append(c.cs.s, "NOOFFSETS")
	return (FtCreateNooffsets)(c)
}

func (c FtCreateTemporary) Withoffsets() FtCreateNooffsetsWithoffsets {
	c.cs.s = append(c.cs.s, "WITHOFFSETS")
	return (FtCreateNooffsetsWithoffsets)(c)
}

func (c FtCreateTemporary) Punctuation(punctuation string) FtCreatePunctuation {
	c.cs.s = append(c.cs.s, "PUNCTUATION", punctuation)
	return (FtCreatePunctuation)(c)
}

func (c FtCreateTemporary) Minstemsize(minstemsize int64) FtCreateMinstemsize {
	c.cs.s = append(c.cs.s, "MINSTEMSIZE", strconv.FormatInt(minstemsize, 10))
	return (FtCreateMinstemsize)(c)
}

func (c FtCreateTemporary) Nostem() FtCreateNostem {
	c.cs.s = append(c.cs.s, "NOSTEM")
	return (FtCreateNostem)(c)
}

func (c FtCreateTemporary) Nohl() FtCreateNohl {
	c.cs.s = append(c.cs.s, "NOHL")
	return (FtCreateNohl)(c)
}

func (c FtCreateTemporary) Nofields() FtCreateNofields {
	c.cs.s = append(c.cs.s, "NOFIELDS")
	return (FtCreateNofields)(c)
}

func (c FtCreateTemporary) Nofreqs() FtCreateNofreqs {
	c.cs.s = append(c.cs.s, "NOFREQS")
	return (FtCreateNofreqs)(c)
}

func (c FtCreateTemporary) Nostopwords() FtCreateNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtCreateNostopwords)(c)
}

func (c FtCreateTemporary) Stopwords(count int64) FtCreateStopwordsStopwords {
	c.cs.s = append(c.cs.s, "STOPWORDS", strconv.FormatInt(count, 10))
	return (FtCreateStopwordsStopwords)(c)
}

func (c FtCreateTemporary) Skipinitialscan() FtCreateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtCreateSkipinitialscan)(c)
}

func (c FtCreateTemporary) Schema() FtCreateSchema {
	c.cs.s = append(c.cs.s, "SCHEMA")
	return (FtCreateSchema)(c)
}

type FtCursorDel Incomplete

func (b Builder) FtCursorDel() (c FtCursorDel) {
	c = FtCursorDel{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.CURSOR", "DEL")
	return c
}

func (c FtCursorDel) Index(index string) FtCursorDelIndex {
	c.cs.s = append(c.cs.s, index)
	return (FtCursorDelIndex)(c)
}

type FtCursorDelCursorId Incomplete

func (c FtCursorDelCursorId) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCursorDelIndex Incomplete

func (c FtCursorDelIndex) CursorId(cursorId int64) FtCursorDelCursorId {
	c.cs.s = append(c.cs.s, strconv.FormatInt(cursorId, 10))
	return (FtCursorDelCursorId)(c)
}

type FtCursorRead Incomplete

func (b Builder) FtCursorRead() (c FtCursorRead) {
	c = FtCursorRead{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.CURSOR", "READ")
	return c
}

func (c FtCursorRead) Index(index string) FtCursorReadIndex {
	c.cs.s = append(c.cs.s, index)
	return (FtCursorReadIndex)(c)
}

type FtCursorReadCount Incomplete

func (c FtCursorReadCount) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCursorReadCursorId Incomplete

func (c FtCursorReadCursorId) Count(readSize int64) FtCursorReadCount {
	c.cs.s = append(c.cs.s, "COUNT", strconv.FormatInt(readSize, 10))
	return (FtCursorReadCount)(c)
}

func (c FtCursorReadCursorId) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtCursorReadIndex Incomplete

func (c FtCursorReadIndex) CursorId(cursorId int64) FtCursorReadCursorId {
	c.cs.s = append(c.cs.s, strconv.FormatInt(cursorId, 10))
	return (FtCursorReadCursorId)(c)
}

type FtDictadd Incomplete

func (b Builder) FtDictadd() (c FtDictadd) {
	c = FtDictadd{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.DICTADD")
	return c
}

func (c FtDictadd) Dict(dict string) FtDictaddDict {
	c.cs.s = append(c.cs.s, dict)
	return (FtDictaddDict)(c)
}

type FtDictaddDict Incomplete

func (c FtDictaddDict) Term(term ...string) FtDictaddTerm {
	c.cs.s = append(c.cs.s, term...)
	return (FtDictaddTerm)(c)
}

type FtDictaddTerm Incomplete

func (c FtDictaddTerm) Term(term ...string) FtDictaddTerm {
	c.cs.s = append(c.cs.s, term...)
	return c
}

func (c FtDictaddTerm) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtDictdel Incomplete

func (b Builder) FtDictdel() (c FtDictdel) {
	c = FtDictdel{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.DICTDEL")
	return c
}

func (c FtDictdel) Dict(dict string) FtDictdelDict {
	c.cs.s = append(c.cs.s, dict)
	return (FtDictdelDict)(c)
}

type FtDictdelDict Incomplete

func (c FtDictdelDict) Term(term ...string) FtDictdelTerm {
	c.cs.s = append(c.cs.s, term...)
	return (FtDictdelTerm)(c)
}

type FtDictdelTerm Incomplete

func (c FtDictdelTerm) Term(term ...string) FtDictdelTerm {
	c.cs.s = append(c.cs.s, term...)
	return c
}

func (c FtDictdelTerm) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtDictdump Incomplete

func (b Builder) FtDictdump() (c FtDictdump) {
	c = FtDictdump{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.DICTDUMP")
	return c
}

func (c FtDictdump) Dict(dict string) FtDictdumpDict {
	c.cs.s = append(c.cs.s, dict)
	return (FtDictdumpDict)(c)
}

type FtDictdumpDict Incomplete

func (c FtDictdumpDict) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtDropindex Incomplete

func (b Builder) FtDropindex() (c FtDropindex) {
	c = FtDropindex{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.DROPINDEX")
	return c
}

func (c FtDropindex) Index(index string) FtDropindexIndex {
	c.cs.s = append(c.cs.s, index)
	return (FtDropindexIndex)(c)
}

type FtDropindexDeleteDocsDd Incomplete

func (c FtDropindexDeleteDocsDd) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtDropindexIndex Incomplete

func (c FtDropindexIndex) Dd() FtDropindexDeleteDocsDd {
	c.cs.s = append(c.cs.s, "DD")
	return (FtDropindexDeleteDocsDd)(c)
}

func (c FtDropindexIndex) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtExplain Incomplete

func (b Builder) FtExplain() (c FtExplain) {
	c = FtExplain{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.EXPLAIN")
	return c
}

func (c FtExplain) Index(index string) FtExplainIndex {
	c.cs.s = append(c.cs.s, index)
	return (FtExplainIndex)(c)
}

type FtExplainDialect Incomplete

func (c FtExplainDialect) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtExplainIndex Incomplete

func (c FtExplainIndex) Query(query string) FtExplainQuery {
	c.cs.s = append(c.cs.s, query)
	return (FtExplainQuery)(c)
}

type FtExplainQuery Incomplete

func (c FtExplainQuery) Dialect(dialect int64) FtExplainDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtExplainDialect)(c)
}

func (c FtExplainQuery) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtExplaincli Incomplete

func (b Builder) FtExplaincli() (c FtExplaincli) {
	c = FtExplaincli{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.EXPLAINCLI")
	return c
}

func (c FtExplaincli) Index(index string) FtExplaincliIndex {
	c.cs.s = append(c.cs.s, index)
	return (FtExplaincliIndex)(c)
}

type FtExplaincliDialect Incomplete

func (c FtExplaincliDialect) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtExplaincliIndex Incomplete

func (c FtExplaincliIndex) Query(query string) FtExplaincliQuery {
	c.cs.s = append(c.cs.s, query)
	return (FtExplaincliQuery)(c)
}

type FtExplaincliQuery Incomplete

func (c FtExplaincliQuery) Dialect(dialect int64) FtExplaincliDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtExplaincliDialect)(c)
}

func (c FtExplaincliQuery) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybrid Incomplete

func (b Builder) FtHybrid() (c FtHybrid) {
	c = FtHybrid{cs: get(), ks: b.ks, cf: int16(readonly)}
	c.cs.s = append(c.cs.s, "FT.HYBRID")
	return c
}

func (c FtHybrid) Index(index string) FtHybridIndex {
	c.cs.s = append(c.cs.s, index)
	return (FtHybridIndex)(c)
}

type FtHybridCombineCombine Incomplete

func (c FtHybridCombineCombine) Rrf(count int64) FtHybridCombineMethodRrfRrf {
	c.cs.s = append(c.cs.s, "RRF", strconv.FormatInt(count, 10))
	return (FtHybridCombineMethodRrfRrf)(c)
}

func (c FtHybridCombineCombine) Linear(count int64) FtHybridCombineMethodLinearLinear {
	c.cs.s = append(c.cs.s, "LINEAR", strconv.FormatInt(count, 10))
	return (FtHybridCombineMethodLinearLinear)(c)
}

func (c FtHybridCombineCombine) Function(count int64) FtHybridCombineMethodFunctionFunction {
	c.cs.s = append(c.cs.s, "FUNCTION", strconv.FormatInt(count, 10))
	return (FtHybridCombineMethodFunctionFunction)(c)
}

type FtHybridCombineMethodFunctionExpr Incomplete

func (c FtHybridCombineMethodFunctionExpr) Window(window int64) FtHybridCombineMethodFunctionWindow {
	c.cs.s = append(c.cs.s, "WINDOW", strconv.FormatInt(window, 10))
	return (FtHybridCombineMethodFunctionWindow)(c)
}

func (c FtHybridCombineMethodFunctionExpr) YieldScoreAs(yieldScoreAs string) FtHybridCombineMethodFunctionYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridCombineMethodFunctionYieldScoreAs)(c)
}

func (c FtHybridCombineMethodFunctionExpr) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridCombineMethodFunctionExpr) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridCombineMethodFunctionExpr) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridCombineMethodFunctionExpr) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridCombineMethodFunctionExpr) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridCombineMethodFunctionExpr) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridCombineMethodFunctionExpr) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridCombineMethodFunctionExpr) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridCombineMethodFunctionExpr) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridCombineMethodFunctionExpr) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridCombineMethodFunctionExpr) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridCombineMethodFunctionExpr) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridCombineMethodFunctionExpr) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridCombineMethodFunctionFunction Incomplete

func (c FtHybridCombineMethodFunctionFunction) Expr(expr string) FtHybridCombineMethodFunctionExpr {
	c.cs.s = append(c.cs.s, "EXPR", expr)
	return (FtHybridCombineMethodFunctionExpr)(c)
}

type FtHybridCombineMethodFunctionWindow Incomplete

func (c FtHybridCombineMethodFunctionWindow) YieldScoreAs(yieldScoreAs string) FtHybridCombineMethodFunctionYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridCombineMethodFunctionYieldScoreAs)(c)
}

func (c FtHybridCombineMethodFunctionWindow) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridCombineMethodFunctionWindow) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridCombineMethodFunctionWindow) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridCombineMethodFunctionWindow) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridCombineMethodFunctionWindow) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridCombineMethodFunctionWindow) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridCombineMethodFunctionWindow) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridCombineMethodFunctionWindow) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridCombineMethodFunctionWindow) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridCombineMethodFunctionWindow) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridCombineMethodFunctionWindow) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridCombineMethodFunctionWindow) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridCombineMethodFunctionWindow) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridCombineMethodFunctionYieldScoreAs Incomplete

func (c FtHybridCombineMethodFunctionYieldScoreAs) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridCombineMethodFunctionYieldScoreAs) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridCombineMethodFunctionYieldScoreAs) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridCombineMethodFunctionYieldScoreAs) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridCombineMethodFunctionYieldScoreAs) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridCombineMethodFunctionYieldScoreAs) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridCombineMethodFunctionYieldScoreAs) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridCombineMethodFunctionYieldScoreAs) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridCombineMethodFunctionYieldScoreAs) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridCombineMethodFunctionYieldScoreAs) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridCombineMethodFunctionYieldScoreAs) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridCombineMethodFunctionYieldScoreAs) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridCombineMethodFunctionYieldScoreAs) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridCombineMethodLinearLinear Incomplete

func (c FtHybridCombineMethodLinearLinear) Alpha(alpha float64) FtHybridCombineMethodLinearWeightsAlpha {
	c.cs.s = append(c.cs.s, "ALPHA", strconv.FormatFloat(alpha, 'f', -1, 64))
	return (FtHybridCombineMethodLinearWeightsAlpha)(c)
}

func (c FtHybridCombineMethodLinearLinear) Window(window int64) FtHybridCombineMethodLinearWindow {
	c.cs.s = append(c.cs.s, "WINDOW", strconv.FormatInt(window, 10))
	return (FtHybridCombineMethodLinearWindow)(c)
}

func (c FtHybridCombineMethodLinearLinear) YieldScoreAs(yieldScoreAs string) FtHybridCombineMethodLinearYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridCombineMethodLinearYieldScoreAs)(c)
}

func (c FtHybridCombineMethodLinearLinear) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridCombineMethodLinearLinear) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridCombineMethodLinearLinear) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridCombineMethodLinearLinear) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridCombineMethodLinearLinear) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridCombineMethodLinearLinear) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridCombineMethodLinearLinear) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridCombineMethodLinearLinear) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridCombineMethodLinearLinear) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridCombineMethodLinearLinear) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridCombineMethodLinearLinear) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridCombineMethodLinearLinear) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridCombineMethodLinearLinear) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridCombineMethodLinearWeightsAlpha Incomplete

func (c FtHybridCombineMethodLinearWeightsAlpha) Beta(beta float64) FtHybridCombineMethodLinearWeightsBeta {
	c.cs.s = append(c.cs.s, "BETA", strconv.FormatFloat(beta, 'f', -1, 64))
	return (FtHybridCombineMethodLinearWeightsBeta)(c)
}

type FtHybridCombineMethodLinearWeightsBeta Incomplete

func (c FtHybridCombineMethodLinearWeightsBeta) Window(window int64) FtHybridCombineMethodLinearWindow {
	c.cs.s = append(c.cs.s, "WINDOW", strconv.FormatInt(window, 10))
	return (FtHybridCombineMethodLinearWindow)(c)
}

func (c FtHybridCombineMethodLinearWeightsBeta) YieldScoreAs(yieldScoreAs string) FtHybridCombineMethodLinearYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridCombineMethodLinearYieldScoreAs)(c)
}

func (c FtHybridCombineMethodLinearWeightsBeta) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridCombineMethodLinearWeightsBeta) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridCombineMethodLinearWeightsBeta) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridCombineMethodLinearWeightsBeta) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridCombineMethodLinearWeightsBeta) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridCombineMethodLinearWeightsBeta) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridCombineMethodLinearWeightsBeta) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridCombineMethodLinearWeightsBeta) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridCombineMethodLinearWeightsBeta) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridCombineMethodLinearWeightsBeta) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridCombineMethodLinearWeightsBeta) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridCombineMethodLinearWeightsBeta) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridCombineMethodLinearWeightsBeta) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridCombineMethodLinearWindow Incomplete

func (c FtHybridCombineMethodLinearWindow) YieldScoreAs(yieldScoreAs string) FtHybridCombineMethodLinearYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridCombineMethodLinearYieldScoreAs)(c)
}

func (c FtHybridCombineMethodLinearWindow) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridCombineMethodLinearWindow) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridCombineMethodLinearWindow) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridCombineMethodLinearWindow) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridCombineMethodLinearWindow) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridCombineMethodLinearWindow) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridCombineMethodLinearWindow) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridCombineMethodLinearWindow) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridCombineMethodLinearWindow) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridCombineMethodLinearWindow) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridCombineMethodLinearWindow) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridCombineMethodLinearWindow) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridCombineMethodLinearWindow) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridCombineMethodLinearYieldScoreAs Incomplete

func (c FtHybridCombineMethodLinearYieldScoreAs) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridCombineMethodLinearYieldScoreAs) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridCombineMethodLinearYieldScoreAs) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridCombineMethodLinearYieldScoreAs) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridCombineMethodLinearYieldScoreAs) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridCombineMethodLinearYieldScoreAs) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridCombineMethodLinearYieldScoreAs) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridCombineMethodLinearYieldScoreAs) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridCombineMethodLinearYieldScoreAs) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridCombineMethodLinearYieldScoreAs) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridCombineMethodLinearYieldScoreAs) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridCombineMethodLinearYieldScoreAs) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridCombineMethodLinearYieldScoreAs) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridCombineMethodRrfConstant Incomplete

func (c FtHybridCombineMethodRrfConstant) Window(window int64) FtHybridCombineMethodRrfWindow {
	c.cs.s = append(c.cs.s, "WINDOW", strconv.FormatInt(window, 10))
	return (FtHybridCombineMethodRrfWindow)(c)
}

func (c FtHybridCombineMethodRrfConstant) YieldScoreAs(yieldScoreAs string) FtHybridCombineMethodRrfYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridCombineMethodRrfYieldScoreAs)(c)
}

func (c FtHybridCombineMethodRrfConstant) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridCombineMethodRrfConstant) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridCombineMethodRrfConstant) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridCombineMethodRrfConstant) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridCombineMethodRrfConstant) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridCombineMethodRrfConstant) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridCombineMethodRrfConstant) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridCombineMethodRrfConstant) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridCombineMethodRrfConstant) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridCombineMethodRrfConstant) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridCombineMethodRrfConstant) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridCombineMethodRrfConstant) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridCombineMethodRrfConstant) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridCombineMethodRrfRrf Incomplete

func (c FtHybridCombineMethodRrfRrf) Constant(constant float64) FtHybridCombineMethodRrfConstant {
	c.cs.s = append(c.cs.s, "CONSTANT", strconv.FormatFloat(constant, 'f', -1, 64))
	return (FtHybridCombineMethodRrfConstant)(c)
}

func (c FtHybridCombineMethodRrfRrf) Window(window int64) FtHybridCombineMethodRrfWindow {
	c.cs.s = append(c.cs.s, "WINDOW", strconv.FormatInt(window, 10))
	return (FtHybridCombineMethodRrfWindow)(c)
}

func (c FtHybridCombineMethodRrfRrf) YieldScoreAs(yieldScoreAs string) FtHybridCombineMethodRrfYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridCombineMethodRrfYieldScoreAs)(c)
}

func (c FtHybridCombineMethodRrfRrf) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridCombineMethodRrfRrf) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridCombineMethodRrfRrf) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridCombineMethodRrfRrf) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridCombineMethodRrfRrf) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridCombineMethodRrfRrf) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridCombineMethodRrfRrf) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridCombineMethodRrfRrf) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridCombineMethodRrfRrf) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridCombineMethodRrfRrf) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridCombineMethodRrfRrf) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridCombineMethodRrfRrf) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridCombineMethodRrfRrf) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridCombineMethodRrfWindow Incomplete

func (c FtHybridCombineMethodRrfWindow) YieldScoreAs(yieldScoreAs string) FtHybridCombineMethodRrfYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridCombineMethodRrfYieldScoreAs)(c)
}

func (c FtHybridCombineMethodRrfWindow) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridCombineMethodRrfWindow) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridCombineMethodRrfWindow) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridCombineMethodRrfWindow) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridCombineMethodRrfWindow) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridCombineMethodRrfWindow) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridCombineMethodRrfWindow) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridCombineMethodRrfWindow) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridCombineMethodRrfWindow) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridCombineMethodRrfWindow) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridCombineMethodRrfWindow) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridCombineMethodRrfWindow) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridCombineMethodRrfWindow) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridCombineMethodRrfYieldScoreAs Incomplete

func (c FtHybridCombineMethodRrfYieldScoreAs) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridCombineMethodRrfYieldScoreAs) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridCombineMethodRrfYieldScoreAs) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridCombineMethodRrfYieldScoreAs) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridCombineMethodRrfYieldScoreAs) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridCombineMethodRrfYieldScoreAs) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridCombineMethodRrfYieldScoreAs) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridCombineMethodRrfYieldScoreAs) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridCombineMethodRrfYieldScoreAs) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridCombineMethodRrfYieldScoreAs) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridCombineMethodRrfYieldScoreAs) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridCombineMethodRrfYieldScoreAs) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridCombineMethodRrfYieldScoreAs) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridCursorCount Incomplete

func (c FtHybridCursorCount) Maxidle(idleTime int64) FtHybridCursorMaxidle {
	c.cs.s = append(c.cs.s, "MAXIDLE", strconv.FormatInt(idleTime, 10))
	return (FtHybridCursorMaxidle)(c)
}

func (c FtHybridCursorCount) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridCursorCount) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridCursorCount) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridCursorMaxidle Incomplete

func (c FtHybridCursorMaxidle) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridCursorMaxidle) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridCursorMaxidle) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridCursorWithcursor Incomplete

func (c FtHybridCursorWithcursor) Count(readSize int64) FtHybridCursorCount {
	c.cs.s = append(c.cs.s, "COUNT", strconv.FormatInt(readSize, 10))
	return (FtHybridCursorCount)(c)
}

func (c FtHybridCursorWithcursor) Maxidle(idleTime int64) FtHybridCursorMaxidle {
	c.cs.s = append(c.cs.s, "MAXIDLE", strconv.FormatInt(idleTime, 10))
	return (FtHybridCursorMaxidle)(c)
}

func (c FtHybridCursorWithcursor) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridCursorWithcursor) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridCursorWithcursor) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridDialect Incomplete

func (c FtHybridDialect) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridIndex Incomplete

func (c FtHybridIndex) Search(query string) FtHybridSearchSearch {
	c.cs.s = append(c.cs.s, "SEARCH", query)
	return (FtHybridSearchSearch)(c)
}

type FtHybridLocalonly Incomplete

func (c FtHybridLocalonly) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridLocalonly) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridLocalonly) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridLocalonly) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridLocalonly) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridLocalonly) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridLocalonly) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridLocalonly) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridLocalonly) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridLocalonly) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridLocalonly) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridLocalonly) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridOpApplyApply Incomplete

func (c FtHybridOpApplyApply) As(name string) FtHybridOpApplyAs {
	c.cs.s = append(c.cs.s, "AS", name)
	return (FtHybridOpApplyAs)(c)
}

type FtHybridOpApplyAs Incomplete

func (c FtHybridOpApplyAs) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridOpApplyAs) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridOpApplyAs) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridOpApplyAs) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridOpApplyAs) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridOpApplyAs) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridOpApplyAs) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridOpApplyAs) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridOpApplyAs) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridOpApplyAs) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridOpApplyAs) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridOpFilter Incomplete

func (c FtHybridOpFilter) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridOpFilter) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridOpFilter) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridOpFilter) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridOpFilter) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridOpFilter) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridOpFilter) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return c
}

func (c FtHybridOpFilter) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridOpFilter) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridOpFilter) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridOpFilter) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridOpGroupbyGroupby Incomplete

func (c FtHybridOpGroupbyGroupby) Property(property ...string) FtHybridOpGroupbyProperty {
	c.cs.s = append(c.cs.s, property...)
	return (FtHybridOpGroupbyProperty)(c)
}

func (c FtHybridOpGroupbyGroupby) Reduce(function string) FtHybridOpGroupbyReduceReduce {
	c.cs.s = append(c.cs.s, "REDUCE", function)
	return (FtHybridOpGroupbyReduceReduce)(c)
}

func (c FtHybridOpGroupbyGroupby) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return c
}

func (c FtHybridOpGroupbyGroupby) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridOpGroupbyGroupby) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridOpGroupbyGroupby) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridOpGroupbyGroupby) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridOpGroupbyGroupby) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridOpGroupbyGroupby) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridOpGroupbyGroupby) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridOpGroupbyGroupby) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridOpGroupbyGroupby) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridOpGroupbyGroupby) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridOpGroupbyProperty Incomplete

func (c FtHybridOpGroupbyProperty) Property(property ...string) FtHybridOpGroupbyProperty {
	c.cs.s = append(c.cs.s, property...)
	return c
}

func (c FtHybridOpGroupbyProperty) Reduce(function string) FtHybridOpGroupbyReduceReduce {
	c.cs.s = append(c.cs.s, "REDUCE", function)
	return (FtHybridOpGroupbyReduceReduce)(c)
}

func (c FtHybridOpGroupbyProperty) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridOpGroupbyProperty) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridOpGroupbyProperty) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridOpGroupbyProperty) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridOpGroupbyProperty) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridOpGroupbyProperty) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridOpGroupbyProperty) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridOpGroupbyProperty) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridOpGroupbyProperty) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridOpGroupbyProperty) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridOpGroupbyProperty) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridOpGroupbyReduceArg Incomplete

func (c FtHybridOpGroupbyReduceArg) Arg(arg ...string) FtHybridOpGroupbyReduceArg {
	c.cs.s = append(c.cs.s, arg...)
	return c
}

func (c FtHybridOpGroupbyReduceArg) As(as string) FtHybridOpGroupbyReduceAs {
	c.cs.s = append(c.cs.s, "AS", as)
	return (FtHybridOpGroupbyReduceAs)(c)
}

func (c FtHybridOpGroupbyReduceArg) Reduce(function string) FtHybridOpGroupbyReduceReduce {
	c.cs.s = append(c.cs.s, "REDUCE", function)
	return (FtHybridOpGroupbyReduceReduce)(c)
}

func (c FtHybridOpGroupbyReduceArg) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridOpGroupbyReduceArg) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridOpGroupbyReduceArg) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridOpGroupbyReduceArg) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridOpGroupbyReduceArg) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridOpGroupbyReduceArg) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridOpGroupbyReduceArg) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridOpGroupbyReduceArg) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridOpGroupbyReduceArg) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridOpGroupbyReduceArg) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridOpGroupbyReduceArg) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridOpGroupbyReduceAs Incomplete

func (c FtHybridOpGroupbyReduceAs) Reduce(function string) FtHybridOpGroupbyReduceReduce {
	c.cs.s = append(c.cs.s, "REDUCE", function)
	return (FtHybridOpGroupbyReduceReduce)(c)
}

func (c FtHybridOpGroupbyReduceAs) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridOpGroupbyReduceAs) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridOpGroupbyReduceAs) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridOpGroupbyReduceAs) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridOpGroupbyReduceAs) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridOpGroupbyReduceAs) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridOpGroupbyReduceAs) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridOpGroupbyReduceAs) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridOpGroupbyReduceAs) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridOpGroupbyReduceAs) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridOpGroupbyReduceAs) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridOpGroupbyReduceNargs Incomplete

func (c FtHybridOpGroupbyReduceNargs) Arg(arg ...string) FtHybridOpGroupbyReduceArg {
	c.cs.s = append(c.cs.s, arg...)
	return (FtHybridOpGroupbyReduceArg)(c)
}

func (c FtHybridOpGroupbyReduceNargs) As(as string) FtHybridOpGroupbyReduceAs {
	c.cs.s = append(c.cs.s, "AS", as)
	return (FtHybridOpGroupbyReduceAs)(c)
}

func (c FtHybridOpGroupbyReduceNargs) Reduce(function string) FtHybridOpGroupbyReduceReduce {
	c.cs.s = append(c.cs.s, "REDUCE", function)
	return (FtHybridOpGroupbyReduceReduce)(c)
}

func (c FtHybridOpGroupbyReduceNargs) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridOpGroupbyReduceNargs) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridOpGroupbyReduceNargs) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridOpGroupbyReduceNargs) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridOpGroupbyReduceNargs) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridOpGroupbyReduceNargs) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridOpGroupbyReduceNargs) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridOpGroupbyReduceNargs) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridOpGroupbyReduceNargs) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridOpGroupbyReduceNargs) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridOpGroupbyReduceNargs) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridOpGroupbyReduceReduce Incomplete

func (c FtHybridOpGroupbyReduceReduce) Nargs(nargs int64) FtHybridOpGroupbyReduceNargs {
	c.cs.s = append(c.cs.s, strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyReduceNargs)(c)
}

type FtHybridOpLimitLimit Incomplete

func (c FtHybridOpLimitLimit) OffsetNum(offset int64, num int64) FtHybridOpLimitOffsetNum {
	c.cs.s = append(c.cs.s, strconv.FormatInt(offset, 10), strconv.FormatInt(num, 10))
	return (FtHybridOpLimitOffsetNum)(c)
}

type FtHybridOpLimitOffsetNum Incomplete

func (c FtHybridOpLimitOffsetNum) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridOpLimitOffsetNum) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridOpLimitOffsetNum) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridOpLimitOffsetNum) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridOpLimitOffsetNum) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridOpLimitOffsetNum) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridOpLimitOffsetNum) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridOpLimitOffsetNum) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridOpLimitOffsetNum) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridOpLimitOffsetNum) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridOpLimitOffsetNum) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridOpLoadAs Incomplete

func (c FtHybridOpLoadAs) Field(field ...string) FtHybridOpLoadField {
	c.cs.s = append(c.cs.s, field...)
	return (FtHybridOpLoadField)(c)
}

func (c FtHybridOpLoadAs) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridOpLoadAs) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridOpLoadAs) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridOpLoadAs) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridOpLoadAs) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridOpLoadAs) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridOpLoadAs) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridOpLoadAs) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridOpLoadAs) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridOpLoadAs) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridOpLoadAs) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridOpLoadField Incomplete

func (c FtHybridOpLoadField) Field(field ...string) FtHybridOpLoadField {
	c.cs.s = append(c.cs.s, field...)
	return c
}

func (c FtHybridOpLoadField) As(alias string) FtHybridOpLoadAs {
	c.cs.s = append(c.cs.s, "AS", alias)
	return (FtHybridOpLoadAs)(c)
}

func (c FtHybridOpLoadField) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridOpLoadField) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridOpLoadField) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridOpLoadField) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridOpLoadField) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridOpLoadField) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridOpLoadField) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridOpLoadField) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridOpLoadField) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridOpLoadField) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridOpLoadField) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridOpLoadLoad Incomplete

func (c FtHybridOpLoadLoad) Field(field ...string) FtHybridOpLoadField {
	c.cs.s = append(c.cs.s, field...)
	return (FtHybridOpLoadField)(c)
}

type FtHybridOpLoadallLoadAll Incomplete

func (c FtHybridOpLoadallLoadAll) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridOpLoadallLoadAll) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridOpLoadallLoadAll) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridOpLoadallLoadAll) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridOpLoadallLoadAll) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridOpLoadallLoadAll) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridOpLoadallLoadAll) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return c
}

func (c FtHybridOpLoadallLoadAll) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridOpLoadallLoadAll) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridOpLoadallLoadAll) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridOpLoadallLoadAll) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridOpSortbyFieldsOrderAsc Incomplete

func (c FtHybridOpSortbyFieldsOrderAsc) Property(property string) FtHybridOpSortbyFieldsProperty {
	c.cs.s = append(c.cs.s, property)
	return (FtHybridOpSortbyFieldsProperty)(c)
}

func (c FtHybridOpSortbyFieldsOrderAsc) Max(num int64) FtHybridOpSortbyMax {
	c.cs.s = append(c.cs.s, "MAX", strconv.FormatInt(num, 10))
	return (FtHybridOpSortbyMax)(c)
}

func (c FtHybridOpSortbyFieldsOrderAsc) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridOpSortbyFieldsOrderAsc) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridOpSortbyFieldsOrderAsc) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridOpSortbyFieldsOrderAsc) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridOpSortbyFieldsOrderAsc) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridOpSortbyFieldsOrderAsc) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridOpSortbyFieldsOrderAsc) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridOpSortbyFieldsOrderAsc) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridOpSortbyFieldsOrderAsc) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridOpSortbyFieldsOrderAsc) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridOpSortbyFieldsOrderAsc) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridOpSortbyFieldsOrderDesc Incomplete

func (c FtHybridOpSortbyFieldsOrderDesc) Property(property string) FtHybridOpSortbyFieldsProperty {
	c.cs.s = append(c.cs.s, property)
	return (FtHybridOpSortbyFieldsProperty)(c)
}

func (c FtHybridOpSortbyFieldsOrderDesc) Max(num int64) FtHybridOpSortbyMax {
	c.cs.s = append(c.cs.s, "MAX", strconv.FormatInt(num, 10))
	return (FtHybridOpSortbyMax)(c)
}

func (c FtHybridOpSortbyFieldsOrderDesc) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridOpSortbyFieldsOrderDesc) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridOpSortbyFieldsOrderDesc) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridOpSortbyFieldsOrderDesc) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridOpSortbyFieldsOrderDesc) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridOpSortbyFieldsOrderDesc) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridOpSortbyFieldsOrderDesc) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridOpSortbyFieldsOrderDesc) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridOpSortbyFieldsOrderDesc) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridOpSortbyFieldsOrderDesc) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridOpSortbyFieldsOrderDesc) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridOpSortbyFieldsProperty Incomplete

func (c FtHybridOpSortbyFieldsProperty) Asc() FtHybridOpSortbyFieldsOrderAsc {
	c.cs.s = append(c.cs.s, "ASC")
	return (FtHybridOpSortbyFieldsOrderAsc)(c)
}

func (c FtHybridOpSortbyFieldsProperty) Desc() FtHybridOpSortbyFieldsOrderDesc {
	c.cs.s = append(c.cs.s, "DESC")
	return (FtHybridOpSortbyFieldsOrderDesc)(c)
}

func (c FtHybridOpSortbyFieldsProperty) Property(property string) FtHybridOpSortbyFieldsProperty {
	c.cs.s = append(c.cs.s, property)
	return c
}

func (c FtHybridOpSortbyFieldsProperty) Max(num int64) FtHybridOpSortbyMax {
	c.cs.s = append(c.cs.s, "MAX", strconv.FormatInt(num, 10))
	return (FtHybridOpSortbyMax)(c)
}

func (c FtHybridOpSortbyFieldsProperty) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridOpSortbyFieldsProperty) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridOpSortbyFieldsProperty) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridOpSortbyFieldsProperty) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridOpSortbyFieldsProperty) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridOpSortbyFieldsProperty) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridOpSortbyFieldsProperty) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridOpSortbyFieldsProperty) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridOpSortbyFieldsProperty) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridOpSortbyFieldsProperty) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridOpSortbyFieldsProperty) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridOpSortbyMax Incomplete

func (c FtHybridOpSortbyMax) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridOpSortbyMax) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridOpSortbyMax) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridOpSortbyMax) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridOpSortbyMax) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridOpSortbyMax) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridOpSortbyMax) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridOpSortbyMax) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridOpSortbyMax) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridOpSortbyMax) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridOpSortbyMax) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridOpSortbySortby Incomplete

func (c FtHybridOpSortbySortby) Property(property string) FtHybridOpSortbyFieldsProperty {
	c.cs.s = append(c.cs.s, property)
	return (FtHybridOpSortbyFieldsProperty)(c)
}

type FtHybridParamsNameValue Incomplete

func (c FtHybridParamsNameValue) NameValue(name string, value string) FtHybridParamsNameValue {
	c.cs.s = append(c.cs.s, name, value)
	return c
}

func (c FtHybridParamsNameValue) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridParamsNameValue) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridParamsNargs Incomplete

func (c FtHybridParamsNargs) NameValue() FtHybridParamsNameValue {
	return (FtHybridParamsNameValue)(c)
}

type FtHybridParamsParams Incomplete

func (c FtHybridParamsParams) Nargs(nargs int64) FtHybridParamsNargs {
	c.cs.s = append(c.cs.s, strconv.FormatInt(nargs, 10))
	return (FtHybridParamsNargs)(c)
}

type FtHybridSearchScorer Incomplete

func (c FtHybridSearchScorer) YieldScoreAs(yieldScoreAs string) FtHybridSearchYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridSearchYieldScoreAs)(c)
}

func (c FtHybridSearchScorer) Vsim(field string) FtHybridVsimVsim {
	c.cs.s = append(c.cs.s, "VSIM", field)
	return (FtHybridVsimVsim)(c)
}

type FtHybridSearchSearch Incomplete

func (c FtHybridSearchSearch) Scorer(scorer string) FtHybridSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtHybridSearchScorer)(c)
}

func (c FtHybridSearchSearch) YieldScoreAs(yieldScoreAs string) FtHybridSearchYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridSearchYieldScoreAs)(c)
}

func (c FtHybridSearchSearch) Vsim(field string) FtHybridVsimVsim {
	c.cs.s = append(c.cs.s, "VSIM", field)
	return (FtHybridVsimVsim)(c)
}

type FtHybridSearchYieldScoreAs Incomplete

func (c FtHybridSearchYieldScoreAs) Vsim(field string) FtHybridVsimVsim {
	c.cs.s = append(c.cs.s, "VSIM", field)
	return (FtHybridVsimVsim)(c)
}

type FtHybridTimeout Incomplete

func (c FtHybridTimeout) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridTimeout) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridTimeout) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridTimeout) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridTimeout) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridTimeout) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridTimeout) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridTimeout) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridTimeout) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridTimeout) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridTimeout) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridVsimKnnEfRuntime Incomplete

func (c FtHybridVsimKnnEfRuntime) ShardKRatio(shardKRatio float64) FtHybridVsimKnnShardKRatio {
	c.cs.s = append(c.cs.s, "SHARD_K_RATIO", strconv.FormatFloat(shardKRatio, 'f', -1, 64))
	return (FtHybridVsimKnnShardKRatio)(c)
}

func (c FtHybridVsimKnnEfRuntime) FilterCount(filterCount int64) FtHybridVsimVsimFilterCountedFilterCount {
	c.cs.s = append(c.cs.s, "FILTER", strconv.FormatInt(filterCount, 10))
	return (FtHybridVsimVsimFilterCountedFilterCount)(c)
}

func (c FtHybridVsimKnnEfRuntime) Filter(filter string) FtHybridVsimVsimFilterFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridVsimVsimFilterFilter)(c)
}

func (c FtHybridVsimKnnEfRuntime) YieldScoreAs(yieldScoreAs string) FtHybridVsimYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridVsimYieldScoreAs)(c)
}

func (c FtHybridVsimKnnEfRuntime) Combine() FtHybridCombineCombine {
	c.cs.s = append(c.cs.s, "COMBINE")
	return (FtHybridCombineCombine)(c)
}

func (c FtHybridVsimKnnEfRuntime) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridVsimKnnEfRuntime) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridVsimKnnEfRuntime) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridVsimKnnEfRuntime) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridVsimKnnEfRuntime) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridVsimKnnEfRuntime) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridVsimKnnEfRuntime) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridVsimKnnEfRuntime) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridVsimKnnEfRuntime) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridVsimKnnEfRuntime) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridVsimKnnEfRuntime) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridVsimKnnEfRuntime) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridVsimKnnK Incomplete

func (c FtHybridVsimKnnK) EfRuntime(efRuntime int64) FtHybridVsimKnnEfRuntime {
	c.cs.s = append(c.cs.s, "EF_RUNTIME", strconv.FormatInt(efRuntime, 10))
	return (FtHybridVsimKnnEfRuntime)(c)
}

func (c FtHybridVsimKnnK) ShardKRatio(shardKRatio float64) FtHybridVsimKnnShardKRatio {
	c.cs.s = append(c.cs.s, "SHARD_K_RATIO", strconv.FormatFloat(shardKRatio, 'f', -1, 64))
	return (FtHybridVsimKnnShardKRatio)(c)
}

func (c FtHybridVsimKnnK) FilterCount(filterCount int64) FtHybridVsimVsimFilterCountedFilterCount {
	c.cs.s = append(c.cs.s, "FILTER", strconv.FormatInt(filterCount, 10))
	return (FtHybridVsimVsimFilterCountedFilterCount)(c)
}

func (c FtHybridVsimKnnK) Filter(filter string) FtHybridVsimVsimFilterFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridVsimVsimFilterFilter)(c)
}

func (c FtHybridVsimKnnK) YieldScoreAs(yieldScoreAs string) FtHybridVsimYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridVsimYieldScoreAs)(c)
}

func (c FtHybridVsimKnnK) Combine() FtHybridCombineCombine {
	c.cs.s = append(c.cs.s, "COMBINE")
	return (FtHybridCombineCombine)(c)
}

func (c FtHybridVsimKnnK) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridVsimKnnK) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridVsimKnnK) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridVsimKnnK) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridVsimKnnK) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridVsimKnnK) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridVsimKnnK) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridVsimKnnK) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridVsimKnnK) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridVsimKnnK) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridVsimKnnK) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridVsimKnnK) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridVsimKnnKnn Incomplete

func (c FtHybridVsimKnnKnn) K(k int64) FtHybridVsimKnnK {
	c.cs.s = append(c.cs.s, "K", strconv.FormatInt(k, 10))
	return (FtHybridVsimKnnK)(c)
}

func (c FtHybridVsimKnnKnn) EfRuntime(efRuntime int64) FtHybridVsimKnnEfRuntime {
	c.cs.s = append(c.cs.s, "EF_RUNTIME", strconv.FormatInt(efRuntime, 10))
	return (FtHybridVsimKnnEfRuntime)(c)
}

func (c FtHybridVsimKnnKnn) ShardKRatio(shardKRatio float64) FtHybridVsimKnnShardKRatio {
	c.cs.s = append(c.cs.s, "SHARD_K_RATIO", strconv.FormatFloat(shardKRatio, 'f', -1, 64))
	return (FtHybridVsimKnnShardKRatio)(c)
}

func (c FtHybridVsimKnnKnn) FilterCount(filterCount int64) FtHybridVsimVsimFilterCountedFilterCount {
	c.cs.s = append(c.cs.s, "FILTER", strconv.FormatInt(filterCount, 10))
	return (FtHybridVsimVsimFilterCountedFilterCount)(c)
}

func (c FtHybridVsimKnnKnn) Filter(filter string) FtHybridVsimVsimFilterFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridVsimVsimFilterFilter)(c)
}

func (c FtHybridVsimKnnKnn) YieldScoreAs(yieldScoreAs string) FtHybridVsimYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridVsimYieldScoreAs)(c)
}

func (c FtHybridVsimKnnKnn) Combine() FtHybridCombineCombine {
	c.cs.s = append(c.cs.s, "COMBINE")
	return (FtHybridCombineCombine)(c)
}

func (c FtHybridVsimKnnKnn) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridVsimKnnKnn) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridVsimKnnKnn) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridVsimKnnKnn) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridVsimKnnKnn) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridVsimKnnKnn) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridVsimKnnKnn) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridVsimKnnKnn) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridVsimKnnKnn) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridVsimKnnKnn) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridVsimKnnKnn) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridVsimKnnKnn) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridVsimKnnShardKRatio Incomplete

func (c FtHybridVsimKnnShardKRatio) FilterCount(filterCount int64) FtHybridVsimVsimFilterCountedFilterCount {
	c.cs.s = append(c.cs.s, "FILTER", strconv.FormatInt(filterCount, 10))
	return (FtHybridVsimVsimFilterCountedFilterCount)(c)
}

func (c FtHybridVsimKnnShardKRatio) Filter(filter string) FtHybridVsimVsimFilterFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridVsimVsimFilterFilter)(c)
}

func (c FtHybridVsimKnnShardKRatio) YieldScoreAs(yieldScoreAs string) FtHybridVsimYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridVsimYieldScoreAs)(c)
}

func (c FtHybridVsimKnnShardKRatio) Combine() FtHybridCombineCombine {
	c.cs.s = append(c.cs.s, "COMBINE")
	return (FtHybridCombineCombine)(c)
}

func (c FtHybridVsimKnnShardKRatio) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridVsimKnnShardKRatio) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridVsimKnnShardKRatio) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridVsimKnnShardKRatio) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridVsimKnnShardKRatio) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridVsimKnnShardKRatio) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridVsimKnnShardKRatio) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridVsimKnnShardKRatio) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridVsimKnnShardKRatio) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridVsimKnnShardKRatio) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridVsimKnnShardKRatio) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridVsimKnnShardKRatio) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridVsimParam Incomplete

func (c FtHybridVsimParam) Knn(count int64) FtHybridVsimKnnKnn {
	c.cs.s = append(c.cs.s, "KNN", strconv.FormatInt(count, 10))
	return (FtHybridVsimKnnKnn)(c)
}

func (c FtHybridVsimParam) FilterCount(filterCount int64) FtHybridVsimVsimFilterCountedFilterCount {
	c.cs.s = append(c.cs.s, "FILTER", strconv.FormatInt(filterCount, 10))
	return (FtHybridVsimVsimFilterCountedFilterCount)(c)
}

func (c FtHybridVsimParam) Filter(filter string) FtHybridVsimVsimFilterFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridVsimVsimFilterFilter)(c)
}

func (c FtHybridVsimParam) YieldScoreAs(yieldScoreAs string) FtHybridVsimYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridVsimYieldScoreAs)(c)
}

func (c FtHybridVsimParam) Combine() FtHybridCombineCombine {
	c.cs.s = append(c.cs.s, "COMBINE")
	return (FtHybridCombineCombine)(c)
}

func (c FtHybridVsimParam) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridVsimParam) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridVsimParam) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridVsimParam) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridVsimParam) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridVsimParam) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridVsimParam) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridVsimParam) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridVsimParam) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridVsimParam) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridVsimParam) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridVsimParam) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridVsimVsim Incomplete

func (c FtHybridVsimVsim) Param(param string) FtHybridVsimParam {
	c.cs.s = append(c.cs.s, param)
	return (FtHybridVsimParam)(c)
}

type FtHybridVsimVsimFilterCountedExpression Incomplete

func (c FtHybridVsimVsimFilterCountedExpression) Policy() FtHybridVsimVsimFilterCountedPolicyPolicy {
	c.cs.s = append(c.cs.s, "POLICY")
	return (FtHybridVsimVsimFilterCountedPolicyPolicy)(c)
}

func (c FtHybridVsimVsimFilterCountedExpression) YieldScoreAs(yieldScoreAs string) FtHybridVsimYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridVsimYieldScoreAs)(c)
}

func (c FtHybridVsimVsimFilterCountedExpression) Combine() FtHybridCombineCombine {
	c.cs.s = append(c.cs.s, "COMBINE")
	return (FtHybridCombineCombine)(c)
}

func (c FtHybridVsimVsimFilterCountedExpression) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridVsimVsimFilterCountedExpression) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridVsimVsimFilterCountedExpression) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridVsimVsimFilterCountedExpression) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridVsimVsimFilterCountedExpression) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridVsimVsimFilterCountedExpression) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridVsimVsimFilterCountedExpression) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridVsimVsimFilterCountedExpression) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridVsimVsimFilterCountedExpression) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridVsimVsimFilterCountedExpression) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridVsimVsimFilterCountedExpression) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridVsimVsimFilterCountedExpression) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridVsimVsimFilterCountedExpression) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridVsimVsimFilterCountedFilterCount Incomplete

func (c FtHybridVsimVsimFilterCountedFilterCount) Expression(expression string) FtHybridVsimVsimFilterCountedExpression {
	c.cs.s = append(c.cs.s, expression)
	return (FtHybridVsimVsimFilterCountedExpression)(c)
}

type FtHybridVsimVsimFilterCountedPolicyModeAdhoc Incomplete

func (c FtHybridVsimVsimFilterCountedPolicyModeAdhoc) YieldScoreAs(yieldScoreAs string) FtHybridVsimYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridVsimYieldScoreAs)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeAdhoc) Combine() FtHybridCombineCombine {
	c.cs.s = append(c.cs.s, "COMBINE")
	return (FtHybridCombineCombine)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeAdhoc) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeAdhoc) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeAdhoc) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeAdhoc) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeAdhoc) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeAdhoc) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeAdhoc) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeAdhoc) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeAdhoc) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeAdhoc) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeAdhoc) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeAdhoc) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeAdhoc) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridVsimVsimFilterCountedPolicyModeBatchesBatchSize Incomplete

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatchSize) YieldScoreAs(yieldScoreAs string) FtHybridVsimYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridVsimYieldScoreAs)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatchSize) Combine() FtHybridCombineCombine {
	c.cs.s = append(c.cs.s, "COMBINE")
	return (FtHybridCombineCombine)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatchSize) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatchSize) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatchSize) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatchSize) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatchSize) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatchSize) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatchSize) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatchSize) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatchSize) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatchSize) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatchSize) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatchSize) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatchSize) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridVsimVsimFilterCountedPolicyModeBatchesBatches Incomplete

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatches) BatchSize(batchSize int64) FtHybridVsimVsimFilterCountedPolicyModeBatchesBatchSize {
	c.cs.s = append(c.cs.s, "BATCH_SIZE", strconv.FormatInt(batchSize, 10))
	return (FtHybridVsimVsimFilterCountedPolicyModeBatchesBatchSize)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatches) YieldScoreAs(yieldScoreAs string) FtHybridVsimYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridVsimYieldScoreAs)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatches) Combine() FtHybridCombineCombine {
	c.cs.s = append(c.cs.s, "COMBINE")
	return (FtHybridCombineCombine)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatches) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatches) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatches) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatches) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatches) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatches) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatches) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatches) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatches) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatches) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatches) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatches) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyModeBatchesBatches) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridVsimVsimFilterCountedPolicyPolicy Incomplete

func (c FtHybridVsimVsimFilterCountedPolicyPolicy) Adhoc() FtHybridVsimVsimFilterCountedPolicyModeAdhoc {
	c.cs.s = append(c.cs.s, "ADHOC")
	return (FtHybridVsimVsimFilterCountedPolicyModeAdhoc)(c)
}

func (c FtHybridVsimVsimFilterCountedPolicyPolicy) Batches() FtHybridVsimVsimFilterCountedPolicyModeBatchesBatches {
	c.cs.s = append(c.cs.s, "BATCHES")
	return (FtHybridVsimVsimFilterCountedPolicyModeBatchesBatches)(c)
}

type FtHybridVsimVsimFilterFilter Incomplete

func (c FtHybridVsimVsimFilterFilter) YieldScoreAs(yieldScoreAs string) FtHybridVsimYieldScoreAs {
	c.cs.s = append(c.cs.s, "YIELD_SCORE_AS", yieldScoreAs)
	return (FtHybridVsimYieldScoreAs)(c)
}

func (c FtHybridVsimVsimFilterFilter) Combine() FtHybridCombineCombine {
	c.cs.s = append(c.cs.s, "COMBINE")
	return (FtHybridCombineCombine)(c)
}

func (c FtHybridVsimVsimFilterFilter) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridVsimVsimFilterFilter) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridVsimVsimFilterFilter) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridVsimVsimFilterFilter) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridVsimVsimFilterFilter) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridVsimVsimFilterFilter) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridVsimVsimFilterFilter) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridVsimVsimFilterFilter) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridVsimVsimFilterFilter) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridVsimVsimFilterFilter) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridVsimVsimFilterFilter) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridVsimVsimFilterFilter) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridVsimVsimFilterFilter) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtHybridVsimYieldScoreAs Incomplete

func (c FtHybridVsimYieldScoreAs) Combine() FtHybridCombineCombine {
	c.cs.s = append(c.cs.s, "COMBINE")
	return (FtHybridCombineCombine)(c)
}

func (c FtHybridVsimYieldScoreAs) Localonly() FtHybridLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtHybridLocalonly)(c)
}

func (c FtHybridVsimYieldScoreAs) Timeout(timeout int64) FtHybridTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtHybridTimeout)(c)
}

func (c FtHybridVsimYieldScoreAs) LoadAll() FtHybridOpLoadallLoadAll {
	c.cs.s = append(c.cs.s, "LOAD", "*")
	return (FtHybridOpLoadallLoadAll)(c)
}

func (c FtHybridVsimYieldScoreAs) Load(count int64) FtHybridOpLoadLoad {
	c.cs.s = append(c.cs.s, "LOAD", strconv.FormatInt(count, 10))
	return (FtHybridOpLoadLoad)(c)
}

func (c FtHybridVsimYieldScoreAs) Apply(expression string) FtHybridOpApplyApply {
	c.cs.s = append(c.cs.s, "APPLY", expression)
	return (FtHybridOpApplyApply)(c)
}

func (c FtHybridVsimYieldScoreAs) Groupby(nargs int64) FtHybridOpGroupbyGroupby {
	c.cs.s = append(c.cs.s, "GROUPBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpGroupbyGroupby)(c)
}

func (c FtHybridVsimYieldScoreAs) Sortby(nargs int64) FtHybridOpSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", strconv.FormatInt(nargs, 10))
	return (FtHybridOpSortbySortby)(c)
}

func (c FtHybridVsimYieldScoreAs) Filter(filter string) FtHybridOpFilter {
	c.cs.s = append(c.cs.s, "FILTER", filter)
	return (FtHybridOpFilter)(c)
}

func (c FtHybridVsimYieldScoreAs) Limit() FtHybridOpLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtHybridOpLimitLimit)(c)
}

func (c FtHybridVsimYieldScoreAs) Withcursor() FtHybridCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtHybridCursorWithcursor)(c)
}

func (c FtHybridVsimYieldScoreAs) Params() FtHybridParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtHybridParamsParams)(c)
}

func (c FtHybridVsimYieldScoreAs) Dialect(dialect int64) FtHybridDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtHybridDialect)(c)
}

func (c FtHybridVsimYieldScoreAs) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtInfo Incomplete

func (b Builder) FtInfo() (c FtInfo) {
	c = FtInfo{cs: get(), ks: b.ks, cf: int16(readonly)}
	c.cs.s = append(c.cs.s, "FT.INFO")
	return c
}

func (c FtInfo) Index(index string) FtInfoIndex {
	c.cs.s = append(c.cs.s, index)
	return (FtInfoIndex)(c)
}

type FtInfoConsistencyConsistent Incomplete

func (c FtInfoConsistencyConsistent) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtInfoConsistencyInconsistent Incomplete

func (c FtInfoConsistencyInconsistent) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtInfoIndex Incomplete

func (c FtInfoIndex) Local() FtInfoScopeLocal {
	c.cs.s = append(c.cs.s, "LOCAL")
	return (FtInfoScopeLocal)(c)
}

func (c FtInfoIndex) Primary() FtInfoScopePrimary {
	c.cs.s = append(c.cs.s, "PRIMARY")
	return (FtInfoScopePrimary)(c)
}

func (c FtInfoIndex) Cluster() FtInfoScopeCluster {
	c.cs.s = append(c.cs.s, "CLUSTER")
	return (FtInfoScopeCluster)(c)
}

func (c FtInfoIndex) Allshards() FtInfoShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtInfoShardPolicyAllshards)(c)
}

func (c FtInfoIndex) Someshards() FtInfoShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtInfoShardPolicySomeshards)(c)
}

func (c FtInfoIndex) Consistent() FtInfoConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtInfoConsistencyConsistent)(c)
}

func (c FtInfoIndex) Inconsistent() FtInfoConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtInfoConsistencyInconsistent)(c)
}

func (c FtInfoIndex) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtInfoScopeCluster Incomplete

func (c FtInfoScopeCluster) Allshards() FtInfoShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtInfoShardPolicyAllshards)(c)
}

func (c FtInfoScopeCluster) Someshards() FtInfoShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtInfoShardPolicySomeshards)(c)
}

func (c FtInfoScopeCluster) Consistent() FtInfoConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtInfoConsistencyConsistent)(c)
}

func (c FtInfoScopeCluster) Inconsistent() FtInfoConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtInfoConsistencyInconsistent)(c)
}

func (c FtInfoScopeCluster) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtInfoScopeLocal Incomplete

func (c FtInfoScopeLocal) Allshards() FtInfoShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtInfoShardPolicyAllshards)(c)
}

func (c FtInfoScopeLocal) Someshards() FtInfoShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtInfoShardPolicySomeshards)(c)
}

func (c FtInfoScopeLocal) Consistent() FtInfoConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtInfoConsistencyConsistent)(c)
}

func (c FtInfoScopeLocal) Inconsistent() FtInfoConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtInfoConsistencyInconsistent)(c)
}

func (c FtInfoScopeLocal) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtInfoScopePrimary Incomplete

func (c FtInfoScopePrimary) Allshards() FtInfoShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtInfoShardPolicyAllshards)(c)
}

func (c FtInfoScopePrimary) Someshards() FtInfoShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtInfoShardPolicySomeshards)(c)
}

func (c FtInfoScopePrimary) Consistent() FtInfoConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtInfoConsistencyConsistent)(c)
}

func (c FtInfoScopePrimary) Inconsistent() FtInfoConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtInfoConsistencyInconsistent)(c)
}

func (c FtInfoScopePrimary) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtInfoShardPolicyAllshards Incomplete

func (c FtInfoShardPolicyAllshards) Consistent() FtInfoConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtInfoConsistencyConsistent)(c)
}

func (c FtInfoShardPolicyAllshards) Inconsistent() FtInfoConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtInfoConsistencyInconsistent)(c)
}

func (c FtInfoShardPolicyAllshards) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtInfoShardPolicySomeshards Incomplete

func (c FtInfoShardPolicySomeshards) Consistent() FtInfoConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtInfoConsistencyConsistent)(c)
}

func (c FtInfoShardPolicySomeshards) Inconsistent() FtInfoConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtInfoConsistencyInconsistent)(c)
}

func (c FtInfoShardPolicySomeshards) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtList Incomplete

func (b Builder) FtList() (c FtList) {
	c = FtList{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT._LIST")
	return c
}

func (c FtList) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtProfile Incomplete

func (b Builder) FtProfile() (c FtProfile) {
	c = FtProfile{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.PROFILE")
	return c
}

func (c FtProfile) Index(index string) FtProfileIndex {
	c.cs.s = append(c.cs.s, index)
	return (FtProfileIndex)(c)
}

type FtProfileIndex Incomplete

func (c FtProfileIndex) Search() FtProfileQuerytypeSearch {
	c.cs.s = append(c.cs.s, "SEARCH")
	return (FtProfileQuerytypeSearch)(c)
}

func (c FtProfileIndex) Aggregate() FtProfileQuerytypeAggregate {
	c.cs.s = append(c.cs.s, "AGGREGATE")
	return (FtProfileQuerytypeAggregate)(c)
}

type FtProfileLimited Incomplete

func (c FtProfileLimited) Query(query string) FtProfileQuery {
	c.cs.s = append(c.cs.s, "QUERY", query)
	return (FtProfileQuery)(c)
}

type FtProfileQuery Incomplete

func (c FtProfileQuery) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtProfileQuerytypeAggregate Incomplete

func (c FtProfileQuerytypeAggregate) Limited() FtProfileLimited {
	c.cs.s = append(c.cs.s, "LIMITED")
	return (FtProfileLimited)(c)
}

func (c FtProfileQuerytypeAggregate) Query(query string) FtProfileQuery {
	c.cs.s = append(c.cs.s, "QUERY", query)
	return (FtProfileQuery)(c)
}

type FtProfileQuerytypeSearch Incomplete

func (c FtProfileQuerytypeSearch) Limited() FtProfileLimited {
	c.cs.s = append(c.cs.s, "LIMITED")
	return (FtProfileLimited)(c)
}

func (c FtProfileQuerytypeSearch) Query(query string) FtProfileQuery {
	c.cs.s = append(c.cs.s, "QUERY", query)
	return (FtProfileQuery)(c)
}

type FtSearch Incomplete

func (b Builder) FtSearch() (c FtSearch) {
	c = FtSearch{cs: get(), ks: b.ks, cf: int16(readonly)}
	c.cs.s = append(c.cs.s, "FT.SEARCH")
	return c
}

func (c FtSearch) Index(index string) FtSearchIndex {
	c.cs.s = append(c.cs.s, index)
	return (FtSearchIndex)(c)
}

type FtSearchConsistencyConsistent Incomplete

func (c FtSearchConsistencyConsistent) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchConsistencyConsistent) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchConsistencyConsistent) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchConsistencyInconsistent Incomplete

func (c FtSearchConsistencyInconsistent) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchConsistencyInconsistent) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchConsistencyInconsistent) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchCursorCount Incomplete

func (c FtSearchCursorCount) Maxidle(idleTime int64) FtSearchCursorMaxidle {
	c.cs.s = append(c.cs.s, "MAXIDLE", strconv.FormatInt(idleTime, 10))
	return (FtSearchCursorMaxidle)(c)
}

func (c FtSearchCursorCount) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchCursorMaxidle Incomplete

func (c FtSearchCursorMaxidle) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchCursorWithcursor Incomplete

func (c FtSearchCursorWithcursor) Count(readSize int64) FtSearchCursorCount {
	c.cs.s = append(c.cs.s, "COUNT", strconv.FormatInt(readSize, 10))
	return (FtSearchCursorCount)(c)
}

func (c FtSearchCursorWithcursor) Maxidle(idleTime int64) FtSearchCursorMaxidle {
	c.cs.s = append(c.cs.s, "MAXIDLE", strconv.FormatInt(idleTime, 10))
	return (FtSearchCursorMaxidle)(c)
}

func (c FtSearchCursorWithcursor) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchDialect Incomplete

func (c FtSearchDialect) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchDialect) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchDialect) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchDialect) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchDialect) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchDialect) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchDialect) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchExpander Incomplete

func (c FtSearchExpander) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchExpander) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchExpander) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchExpander) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchExpander) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchExpander) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchExpander) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchExpander) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchExpander) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchExpander) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchExpander) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchExpander) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchExpander) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchExpander) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchExplainscore Incomplete

func (c FtSearchExplainscore) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchExplainscore) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchExplainscore) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchExplainscore) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchExplainscore) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchExplainscore) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchExplainscore) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchExplainscore) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchExplainscore) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchExplainscore) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchExplainscore) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchExplainscore) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchFilterFilter Incomplete

func (c FtSearchFilterFilter) Min(min float64) FtSearchFilterMin {
	c.cs.s = append(c.cs.s, strconv.FormatFloat(min, 'f', -1, 64))
	return (FtSearchFilterMin)(c)
}

type FtSearchFilterMax Incomplete

func (c FtSearchFilterMax) Filter(numericField string) FtSearchFilterFilter {
	c.cs.s = append(c.cs.s, "FILTER", numericField)
	return (FtSearchFilterFilter)(c)
}

func (c FtSearchFilterMax) Geofilter(geoField string) FtSearchGeoFilterGeofilter {
	c.cs.s = append(c.cs.s, "GEOFILTER", geoField)
	return (FtSearchGeoFilterGeofilter)(c)
}

func (c FtSearchFilterMax) Inkeys(count string) FtSearchInKeysInkeys {
	c.cs.s = append(c.cs.s, "INKEYS", count)
	return (FtSearchInKeysInkeys)(c)
}

func (c FtSearchFilterMax) Infields(count string) FtSearchInFieldsInfields {
	c.cs.s = append(c.cs.s, "INFIELDS", count)
	return (FtSearchInFieldsInfields)(c)
}

func (c FtSearchFilterMax) Return(count string) FtSearchReturnReturn {
	c.cs.s = append(c.cs.s, "RETURN", count)
	return (FtSearchReturnReturn)(c)
}

func (c FtSearchFilterMax) Summarize() FtSearchSummarizeSummarize {
	c.cs.s = append(c.cs.s, "SUMMARIZE")
	return (FtSearchSummarizeSummarize)(c)
}

func (c FtSearchFilterMax) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchFilterMax) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchFilterMax) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchFilterMax) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchFilterMax) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchFilterMax) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchFilterMax) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchFilterMax) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchFilterMax) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchFilterMax) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchFilterMax) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchFilterMax) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchFilterMax) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchFilterMax) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchFilterMax) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchFilterMax) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchFilterMax) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchFilterMax) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchFilterMax) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchFilterMax) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchFilterMin Incomplete

func (c FtSearchFilterMin) Max(max float64) FtSearchFilterMax {
	c.cs.s = append(c.cs.s, strconv.FormatFloat(max, 'f', -1, 64))
	return (FtSearchFilterMax)(c)
}

type FtSearchGeoFilterGeofilter Incomplete

func (c FtSearchGeoFilterGeofilter) Lon(lon float64) FtSearchGeoFilterLon {
	c.cs.s = append(c.cs.s, strconv.FormatFloat(lon, 'f', -1, 64))
	return (FtSearchGeoFilterLon)(c)
}

type FtSearchGeoFilterLat Incomplete

func (c FtSearchGeoFilterLat) Radius(radius float64) FtSearchGeoFilterRadius {
	c.cs.s = append(c.cs.s, strconv.FormatFloat(radius, 'f', -1, 64))
	return (FtSearchGeoFilterRadius)(c)
}

type FtSearchGeoFilterLon Incomplete

func (c FtSearchGeoFilterLon) Lat(lat float64) FtSearchGeoFilterLat {
	c.cs.s = append(c.cs.s, strconv.FormatFloat(lat, 'f', -1, 64))
	return (FtSearchGeoFilterLat)(c)
}

type FtSearchGeoFilterRadius Incomplete

func (c FtSearchGeoFilterRadius) M() FtSearchGeoFilterRadiusTypeM {
	c.cs.s = append(c.cs.s, "m")
	return (FtSearchGeoFilterRadiusTypeM)(c)
}

func (c FtSearchGeoFilterRadius) Km() FtSearchGeoFilterRadiusTypeKm {
	c.cs.s = append(c.cs.s, "km")
	return (FtSearchGeoFilterRadiusTypeKm)(c)
}

func (c FtSearchGeoFilterRadius) Mi() FtSearchGeoFilterRadiusTypeMi {
	c.cs.s = append(c.cs.s, "mi")
	return (FtSearchGeoFilterRadiusTypeMi)(c)
}

func (c FtSearchGeoFilterRadius) Ft() FtSearchGeoFilterRadiusTypeFt {
	c.cs.s = append(c.cs.s, "ft")
	return (FtSearchGeoFilterRadiusTypeFt)(c)
}

type FtSearchGeoFilterRadiusTypeFt Incomplete

func (c FtSearchGeoFilterRadiusTypeFt) Geofilter(geoField string) FtSearchGeoFilterGeofilter {
	c.cs.s = append(c.cs.s, "GEOFILTER", geoField)
	return (FtSearchGeoFilterGeofilter)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Inkeys(count string) FtSearchInKeysInkeys {
	c.cs.s = append(c.cs.s, "INKEYS", count)
	return (FtSearchInKeysInkeys)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Infields(count string) FtSearchInFieldsInfields {
	c.cs.s = append(c.cs.s, "INFIELDS", count)
	return (FtSearchInFieldsInfields)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Return(count string) FtSearchReturnReturn {
	c.cs.s = append(c.cs.s, "RETURN", count)
	return (FtSearchReturnReturn)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Summarize() FtSearchSummarizeSummarize {
	c.cs.s = append(c.cs.s, "SUMMARIZE")
	return (FtSearchSummarizeSummarize)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchGeoFilterRadiusTypeFt) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchGeoFilterRadiusTypeKm Incomplete

func (c FtSearchGeoFilterRadiusTypeKm) Geofilter(geoField string) FtSearchGeoFilterGeofilter {
	c.cs.s = append(c.cs.s, "GEOFILTER", geoField)
	return (FtSearchGeoFilterGeofilter)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Inkeys(count string) FtSearchInKeysInkeys {
	c.cs.s = append(c.cs.s, "INKEYS", count)
	return (FtSearchInKeysInkeys)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Infields(count string) FtSearchInFieldsInfields {
	c.cs.s = append(c.cs.s, "INFIELDS", count)
	return (FtSearchInFieldsInfields)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Return(count string) FtSearchReturnReturn {
	c.cs.s = append(c.cs.s, "RETURN", count)
	return (FtSearchReturnReturn)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Summarize() FtSearchSummarizeSummarize {
	c.cs.s = append(c.cs.s, "SUMMARIZE")
	return (FtSearchSummarizeSummarize)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchGeoFilterRadiusTypeKm) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchGeoFilterRadiusTypeM Incomplete

func (c FtSearchGeoFilterRadiusTypeM) Geofilter(geoField string) FtSearchGeoFilterGeofilter {
	c.cs.s = append(c.cs.s, "GEOFILTER", geoField)
	return (FtSearchGeoFilterGeofilter)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Inkeys(count string) FtSearchInKeysInkeys {
	c.cs.s = append(c.cs.s, "INKEYS", count)
	return (FtSearchInKeysInkeys)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Infields(count string) FtSearchInFieldsInfields {
	c.cs.s = append(c.cs.s, "INFIELDS", count)
	return (FtSearchInFieldsInfields)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Return(count string) FtSearchReturnReturn {
	c.cs.s = append(c.cs.s, "RETURN", count)
	return (FtSearchReturnReturn)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Summarize() FtSearchSummarizeSummarize {
	c.cs.s = append(c.cs.s, "SUMMARIZE")
	return (FtSearchSummarizeSummarize)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchGeoFilterRadiusTypeM) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchGeoFilterRadiusTypeMi Incomplete

func (c FtSearchGeoFilterRadiusTypeMi) Geofilter(geoField string) FtSearchGeoFilterGeofilter {
	c.cs.s = append(c.cs.s, "GEOFILTER", geoField)
	return (FtSearchGeoFilterGeofilter)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Inkeys(count string) FtSearchInKeysInkeys {
	c.cs.s = append(c.cs.s, "INKEYS", count)
	return (FtSearchInKeysInkeys)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Infields(count string) FtSearchInFieldsInfields {
	c.cs.s = append(c.cs.s, "INFIELDS", count)
	return (FtSearchInFieldsInfields)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Return(count string) FtSearchReturnReturn {
	c.cs.s = append(c.cs.s, "RETURN", count)
	return (FtSearchReturnReturn)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Summarize() FtSearchSummarizeSummarize {
	c.cs.s = append(c.cs.s, "SUMMARIZE")
	return (FtSearchSummarizeSummarize)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchGeoFilterRadiusTypeMi) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchHighlightFieldsField Incomplete

func (c FtSearchHighlightFieldsField) Field(field ...string) FtSearchHighlightFieldsField {
	c.cs.s = append(c.cs.s, field...)
	return c
}

func (c FtSearchHighlightFieldsField) Tags() FtSearchHighlightTagsTags {
	c.cs.s = append(c.cs.s, "TAGS")
	return (FtSearchHighlightTagsTags)(c)
}

func (c FtSearchHighlightFieldsField) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchHighlightFieldsField) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchHighlightFieldsField) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchHighlightFieldsField) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchHighlightFieldsField) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchHighlightFieldsField) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchHighlightFieldsField) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchHighlightFieldsField) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchHighlightFieldsField) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchHighlightFieldsField) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchHighlightFieldsField) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchHighlightFieldsField) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchHighlightFieldsField) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchHighlightFieldsField) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchHighlightFieldsField) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchHighlightFieldsField) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchHighlightFieldsField) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchHighlightFieldsField) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchHighlightFieldsField) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchHighlightFieldsFields Incomplete

func (c FtSearchHighlightFieldsFields) Field(field ...string) FtSearchHighlightFieldsField {
	c.cs.s = append(c.cs.s, field...)
	return (FtSearchHighlightFieldsField)(c)
}

type FtSearchHighlightHighlight Incomplete

func (c FtSearchHighlightHighlight) Fields(count string) FtSearchHighlightFieldsFields {
	c.cs.s = append(c.cs.s, "FIELDS", count)
	return (FtSearchHighlightFieldsFields)(c)
}

func (c FtSearchHighlightHighlight) Tags() FtSearchHighlightTagsTags {
	c.cs.s = append(c.cs.s, "TAGS")
	return (FtSearchHighlightTagsTags)(c)
}

func (c FtSearchHighlightHighlight) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchHighlightHighlight) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchHighlightHighlight) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchHighlightHighlight) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchHighlightHighlight) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchHighlightHighlight) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchHighlightHighlight) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchHighlightHighlight) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchHighlightHighlight) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchHighlightHighlight) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchHighlightHighlight) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchHighlightHighlight) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchHighlightHighlight) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchHighlightHighlight) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchHighlightHighlight) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchHighlightHighlight) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchHighlightHighlight) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchHighlightHighlight) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchHighlightHighlight) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchHighlightTagsOpenClose Incomplete

func (c FtSearchHighlightTagsOpenClose) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchHighlightTagsOpenClose) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchHighlightTagsOpenClose) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchHighlightTagsOpenClose) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchHighlightTagsOpenClose) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchHighlightTagsOpenClose) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchHighlightTagsOpenClose) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchHighlightTagsOpenClose) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchHighlightTagsOpenClose) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchHighlightTagsOpenClose) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchHighlightTagsOpenClose) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchHighlightTagsOpenClose) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchHighlightTagsOpenClose) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchHighlightTagsOpenClose) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchHighlightTagsOpenClose) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchHighlightTagsOpenClose) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchHighlightTagsOpenClose) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchHighlightTagsOpenClose) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchHighlightTagsOpenClose) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchHighlightTagsTags Incomplete

func (c FtSearchHighlightTagsTags) OpenClose(open string, close string) FtSearchHighlightTagsOpenClose {
	c.cs.s = append(c.cs.s, open, close)
	return (FtSearchHighlightTagsOpenClose)(c)
}

type FtSearchInFieldsField Incomplete

func (c FtSearchInFieldsField) Field(field ...string) FtSearchInFieldsField {
	c.cs.s = append(c.cs.s, field...)
	return c
}

func (c FtSearchInFieldsField) Return(count string) FtSearchReturnReturn {
	c.cs.s = append(c.cs.s, "RETURN", count)
	return (FtSearchReturnReturn)(c)
}

func (c FtSearchInFieldsField) Summarize() FtSearchSummarizeSummarize {
	c.cs.s = append(c.cs.s, "SUMMARIZE")
	return (FtSearchSummarizeSummarize)(c)
}

func (c FtSearchInFieldsField) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchInFieldsField) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchInFieldsField) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchInFieldsField) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchInFieldsField) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchInFieldsField) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchInFieldsField) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchInFieldsField) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchInFieldsField) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchInFieldsField) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchInFieldsField) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchInFieldsField) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchInFieldsField) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchInFieldsField) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchInFieldsField) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchInFieldsField) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchInFieldsField) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchInFieldsField) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchInFieldsField) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchInFieldsField) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchInFieldsInfields Incomplete

func (c FtSearchInFieldsInfields) Field(field ...string) FtSearchInFieldsField {
	c.cs.s = append(c.cs.s, field...)
	return (FtSearchInFieldsField)(c)
}

type FtSearchInKeysInkeys Incomplete

func (c FtSearchInKeysInkeys) Key(key ...string) FtSearchInKeysKey {
	c.cs.s = append(c.cs.s, key...)
	return (FtSearchInKeysKey)(c)
}

type FtSearchInKeysKey Incomplete

func (c FtSearchInKeysKey) Key(key ...string) FtSearchInKeysKey {
	c.cs.s = append(c.cs.s, key...)
	return c
}

func (c FtSearchInKeysKey) Infields(count string) FtSearchInFieldsInfields {
	c.cs.s = append(c.cs.s, "INFIELDS", count)
	return (FtSearchInFieldsInfields)(c)
}

func (c FtSearchInKeysKey) Return(count string) FtSearchReturnReturn {
	c.cs.s = append(c.cs.s, "RETURN", count)
	return (FtSearchReturnReturn)(c)
}

func (c FtSearchInKeysKey) Summarize() FtSearchSummarizeSummarize {
	c.cs.s = append(c.cs.s, "SUMMARIZE")
	return (FtSearchSummarizeSummarize)(c)
}

func (c FtSearchInKeysKey) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchInKeysKey) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchInKeysKey) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchInKeysKey) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchInKeysKey) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchInKeysKey) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchInKeysKey) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchInKeysKey) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchInKeysKey) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchInKeysKey) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchInKeysKey) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchInKeysKey) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchInKeysKey) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchInKeysKey) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchInKeysKey) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchInKeysKey) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchInKeysKey) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchInKeysKey) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchInKeysKey) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchInKeysKey) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchIndex Incomplete

func (c FtSearchIndex) Query(query string) FtSearchQuery {
	c.cs.s = append(c.cs.s, query)
	return (FtSearchQuery)(c)
}

type FtSearchLanguage Incomplete

func (c FtSearchLanguage) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchLanguage) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchLanguage) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchLanguage) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchLanguage) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchLanguage) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchLanguage) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchLanguage) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchLanguage) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchLanguage) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchLanguage) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchLanguage) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchLanguage) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchLanguage) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchLanguage) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchLimitLimit Incomplete

func (c FtSearchLimitLimit) OffsetNum(offset int64, num int64) FtSearchLimitOffsetNum {
	c.cs.s = append(c.cs.s, strconv.FormatInt(offset, 10), strconv.FormatInt(num, 10))
	return (FtSearchLimitOffsetNum)(c)
}

type FtSearchLimitOffsetNum Incomplete

func (c FtSearchLimitOffsetNum) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchLimitOffsetNum) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchLimitOffsetNum) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchLimitOffsetNum) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchLimitOffsetNum) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchLimitOffsetNum) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchLimitOffsetNum) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchLimitOffsetNum) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchLimitOffsetNum) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchLocalonly Incomplete

func (c FtSearchLocalonly) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchLocalonly) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchNocontent Incomplete

func (c FtSearchNocontent) Verbatim() FtSearchVerbatim {
	c.cs.s = append(c.cs.s, "VERBATIM")
	return (FtSearchVerbatim)(c)
}

func (c FtSearchNocontent) Nostopwords() FtSearchNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtSearchNostopwords)(c)
}

func (c FtSearchNocontent) Withscores() FtSearchWithscores {
	c.cs.s = append(c.cs.s, "WITHSCORES")
	return (FtSearchWithscores)(c)
}

func (c FtSearchNocontent) Withpayloads() FtSearchWithpayloads {
	c.cs.s = append(c.cs.s, "WITHPAYLOADS")
	return (FtSearchWithpayloads)(c)
}

func (c FtSearchNocontent) Withsortkeys() FtSearchWithsortkeys {
	c.cs.s = append(c.cs.s, "WITHSORTKEYS")
	return (FtSearchWithsortkeys)(c)
}

func (c FtSearchNocontent) Filter(numericField string) FtSearchFilterFilter {
	c.cs.s = append(c.cs.s, "FILTER", numericField)
	return (FtSearchFilterFilter)(c)
}

func (c FtSearchNocontent) Geofilter(geoField string) FtSearchGeoFilterGeofilter {
	c.cs.s = append(c.cs.s, "GEOFILTER", geoField)
	return (FtSearchGeoFilterGeofilter)(c)
}

func (c FtSearchNocontent) Inkeys(count string) FtSearchInKeysInkeys {
	c.cs.s = append(c.cs.s, "INKEYS", count)
	return (FtSearchInKeysInkeys)(c)
}

func (c FtSearchNocontent) Infields(count string) FtSearchInFieldsInfields {
	c.cs.s = append(c.cs.s, "INFIELDS", count)
	return (FtSearchInFieldsInfields)(c)
}

func (c FtSearchNocontent) Return(count string) FtSearchReturnReturn {
	c.cs.s = append(c.cs.s, "RETURN", count)
	return (FtSearchReturnReturn)(c)
}

func (c FtSearchNocontent) Summarize() FtSearchSummarizeSummarize {
	c.cs.s = append(c.cs.s, "SUMMARIZE")
	return (FtSearchSummarizeSummarize)(c)
}

func (c FtSearchNocontent) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchNocontent) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchNocontent) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchNocontent) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchNocontent) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchNocontent) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchNocontent) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchNocontent) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchNocontent) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchNocontent) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchNocontent) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchNocontent) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchNocontent) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchNocontent) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchNocontent) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchNocontent) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchNocontent) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchNocontent) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchNocontent) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchNocontent) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchNostopwords Incomplete

func (c FtSearchNostopwords) Withscores() FtSearchWithscores {
	c.cs.s = append(c.cs.s, "WITHSCORES")
	return (FtSearchWithscores)(c)
}

func (c FtSearchNostopwords) Withpayloads() FtSearchWithpayloads {
	c.cs.s = append(c.cs.s, "WITHPAYLOADS")
	return (FtSearchWithpayloads)(c)
}

func (c FtSearchNostopwords) Withsortkeys() FtSearchWithsortkeys {
	c.cs.s = append(c.cs.s, "WITHSORTKEYS")
	return (FtSearchWithsortkeys)(c)
}

func (c FtSearchNostopwords) Filter(numericField string) FtSearchFilterFilter {
	c.cs.s = append(c.cs.s, "FILTER", numericField)
	return (FtSearchFilterFilter)(c)
}

func (c FtSearchNostopwords) Geofilter(geoField string) FtSearchGeoFilterGeofilter {
	c.cs.s = append(c.cs.s, "GEOFILTER", geoField)
	return (FtSearchGeoFilterGeofilter)(c)
}

func (c FtSearchNostopwords) Inkeys(count string) FtSearchInKeysInkeys {
	c.cs.s = append(c.cs.s, "INKEYS", count)
	return (FtSearchInKeysInkeys)(c)
}

func (c FtSearchNostopwords) Infields(count string) FtSearchInFieldsInfields {
	c.cs.s = append(c.cs.s, "INFIELDS", count)
	return (FtSearchInFieldsInfields)(c)
}

func (c FtSearchNostopwords) Return(count string) FtSearchReturnReturn {
	c.cs.s = append(c.cs.s, "RETURN", count)
	return (FtSearchReturnReturn)(c)
}

func (c FtSearchNostopwords) Summarize() FtSearchSummarizeSummarize {
	c.cs.s = append(c.cs.s, "SUMMARIZE")
	return (FtSearchSummarizeSummarize)(c)
}

func (c FtSearchNostopwords) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchNostopwords) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchNostopwords) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchNostopwords) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchNostopwords) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchNostopwords) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchNostopwords) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchNostopwords) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchNostopwords) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchNostopwords) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchNostopwords) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchNostopwords) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchNostopwords) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchNostopwords) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchNostopwords) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchNostopwords) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchNostopwords) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchNostopwords) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchNostopwords) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchNostopwords) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchParamsNameValue Incomplete

func (c FtSearchParamsNameValue) NameValue(name string, value string) FtSearchParamsNameValue {
	c.cs.s = append(c.cs.s, name, value)
	return c
}

func (c FtSearchParamsNameValue) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchParamsNameValue) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchParamsNameValue) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchParamsNameValue) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchParamsNameValue) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchParamsNameValue) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchParamsNameValue) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchParamsNameValue) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchParamsNargs Incomplete

func (c FtSearchParamsNargs) NameValue() FtSearchParamsNameValue {
	return (FtSearchParamsNameValue)(c)
}

type FtSearchParamsParams Incomplete

func (c FtSearchParamsParams) Nargs(nargs int64) FtSearchParamsNargs {
	c.cs.s = append(c.cs.s, strconv.FormatInt(nargs, 10))
	return (FtSearchParamsNargs)(c)
}

type FtSearchPayload Incomplete

func (c FtSearchPayload) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchPayload) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchPayload) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchPayload) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchPayload) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchPayload) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchPayload) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchPayload) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchPayload) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchPayload) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchPayload) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchQuery Incomplete

func (c FtSearchQuery) Nocontent() FtSearchNocontent {
	c.cs.s = append(c.cs.s, "NOCONTENT")
	return (FtSearchNocontent)(c)
}

func (c FtSearchQuery) Verbatim() FtSearchVerbatim {
	c.cs.s = append(c.cs.s, "VERBATIM")
	return (FtSearchVerbatim)(c)
}

func (c FtSearchQuery) Nostopwords() FtSearchNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtSearchNostopwords)(c)
}

func (c FtSearchQuery) Withscores() FtSearchWithscores {
	c.cs.s = append(c.cs.s, "WITHSCORES")
	return (FtSearchWithscores)(c)
}

func (c FtSearchQuery) Withpayloads() FtSearchWithpayloads {
	c.cs.s = append(c.cs.s, "WITHPAYLOADS")
	return (FtSearchWithpayloads)(c)
}

func (c FtSearchQuery) Withsortkeys() FtSearchWithsortkeys {
	c.cs.s = append(c.cs.s, "WITHSORTKEYS")
	return (FtSearchWithsortkeys)(c)
}

func (c FtSearchQuery) Filter(numericField string) FtSearchFilterFilter {
	c.cs.s = append(c.cs.s, "FILTER", numericField)
	return (FtSearchFilterFilter)(c)
}

func (c FtSearchQuery) Geofilter(geoField string) FtSearchGeoFilterGeofilter {
	c.cs.s = append(c.cs.s, "GEOFILTER", geoField)
	return (FtSearchGeoFilterGeofilter)(c)
}

func (c FtSearchQuery) Inkeys(count string) FtSearchInKeysInkeys {
	c.cs.s = append(c.cs.s, "INKEYS", count)
	return (FtSearchInKeysInkeys)(c)
}

func (c FtSearchQuery) Infields(count string) FtSearchInFieldsInfields {
	c.cs.s = append(c.cs.s, "INFIELDS", count)
	return (FtSearchInFieldsInfields)(c)
}

func (c FtSearchQuery) Return(count string) FtSearchReturnReturn {
	c.cs.s = append(c.cs.s, "RETURN", count)
	return (FtSearchReturnReturn)(c)
}

func (c FtSearchQuery) Summarize() FtSearchSummarizeSummarize {
	c.cs.s = append(c.cs.s, "SUMMARIZE")
	return (FtSearchSummarizeSummarize)(c)
}

func (c FtSearchQuery) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchQuery) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchQuery) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchQuery) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchQuery) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchQuery) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchQuery) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchQuery) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchQuery) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchQuery) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchQuery) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchQuery) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchQuery) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchQuery) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchQuery) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchQuery) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchQuery) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchQuery) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchQuery) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchQuery) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchReturnIdentifiersAs Incomplete

func (c FtSearchReturnIdentifiersAs) Identifier(identifier string) FtSearchReturnIdentifiersIdentifier {
	c.cs.s = append(c.cs.s, identifier)
	return (FtSearchReturnIdentifiersIdentifier)(c)
}

func (c FtSearchReturnIdentifiersAs) Summarize() FtSearchSummarizeSummarize {
	c.cs.s = append(c.cs.s, "SUMMARIZE")
	return (FtSearchSummarizeSummarize)(c)
}

func (c FtSearchReturnIdentifiersAs) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchReturnIdentifiersAs) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchReturnIdentifiersAs) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchReturnIdentifiersAs) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchReturnIdentifiersAs) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchReturnIdentifiersAs) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchReturnIdentifiersAs) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchReturnIdentifiersAs) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchReturnIdentifiersAs) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchReturnIdentifiersAs) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchReturnIdentifiersAs) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchReturnIdentifiersAs) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchReturnIdentifiersAs) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchReturnIdentifiersAs) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchReturnIdentifiersAs) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchReturnIdentifiersAs) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchReturnIdentifiersAs) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchReturnIdentifiersAs) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchReturnIdentifiersAs) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchReturnIdentifiersAs) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchReturnIdentifiersIdentifier Incomplete

func (c FtSearchReturnIdentifiersIdentifier) As(property string) FtSearchReturnIdentifiersAs {
	c.cs.s = append(c.cs.s, "AS", property)
	return (FtSearchReturnIdentifiersAs)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Identifier(identifier string) FtSearchReturnIdentifiersIdentifier {
	c.cs.s = append(c.cs.s, identifier)
	return c
}

func (c FtSearchReturnIdentifiersIdentifier) Summarize() FtSearchSummarizeSummarize {
	c.cs.s = append(c.cs.s, "SUMMARIZE")
	return (FtSearchSummarizeSummarize)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchReturnIdentifiersIdentifier) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchReturnReturn Incomplete

func (c FtSearchReturnReturn) Identifier(identifier string) FtSearchReturnIdentifiersIdentifier {
	c.cs.s = append(c.cs.s, identifier)
	return (FtSearchReturnIdentifiersIdentifier)(c)
}

type FtSearchScorer Incomplete

func (c FtSearchScorer) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchScorer) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchScorer) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchScorer) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchScorer) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchScorer) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchScorer) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchScorer) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchScorer) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchScorer) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchScorer) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchScorer) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchScorer) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchShardPolicyAllshards Incomplete

func (c FtSearchShardPolicyAllshards) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchShardPolicyAllshards) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchShardPolicyAllshards) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchShardPolicyAllshards) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchShardPolicyAllshards) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchShardPolicySomeshards Incomplete

func (c FtSearchShardPolicySomeshards) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchShardPolicySomeshards) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchShardPolicySomeshards) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchShardPolicySomeshards) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchShardPolicySomeshards) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchSlop Incomplete

func (c FtSearchSlop) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchSlop) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchSlop) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchSlop) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchSlop) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchSlop) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchSlop) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchSlop) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchSlop) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchSlop) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchSlop) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchSlop) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchSlop) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchSlop) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchSlop) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchSlop) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchSlop) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchSlop) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchSortbyOrderAsc Incomplete

func (c FtSearchSortbyOrderAsc) Withcount() FtSearchSortbyWithcount {
	c.cs.s = append(c.cs.s, "WITHCOUNT")
	return (FtSearchSortbyWithcount)(c)
}

func (c FtSearchSortbyOrderAsc) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchSortbyOrderAsc) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchSortbyOrderAsc) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchSortbyOrderAsc) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchSortbyOrderAsc) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchSortbyOrderAsc) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchSortbyOrderAsc) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchSortbyOrderAsc) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchSortbyOrderAsc) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchSortbyOrderAsc) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchSortbyOrderDesc Incomplete

func (c FtSearchSortbyOrderDesc) Withcount() FtSearchSortbyWithcount {
	c.cs.s = append(c.cs.s, "WITHCOUNT")
	return (FtSearchSortbyWithcount)(c)
}

func (c FtSearchSortbyOrderDesc) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchSortbyOrderDesc) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchSortbyOrderDesc) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchSortbyOrderDesc) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchSortbyOrderDesc) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchSortbyOrderDesc) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchSortbyOrderDesc) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchSortbyOrderDesc) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchSortbyOrderDesc) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchSortbyOrderDesc) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchSortbySortby Incomplete

func (c FtSearchSortbySortby) Asc() FtSearchSortbyOrderAsc {
	c.cs.s = append(c.cs.s, "ASC")
	return (FtSearchSortbyOrderAsc)(c)
}

func (c FtSearchSortbySortby) Desc() FtSearchSortbyOrderDesc {
	c.cs.s = append(c.cs.s, "DESC")
	return (FtSearchSortbyOrderDesc)(c)
}

func (c FtSearchSortbySortby) Withcount() FtSearchSortbyWithcount {
	c.cs.s = append(c.cs.s, "WITHCOUNT")
	return (FtSearchSortbyWithcount)(c)
}

func (c FtSearchSortbySortby) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchSortbySortby) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchSortbySortby) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchSortbySortby) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchSortbySortby) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchSortbySortby) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchSortbySortby) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchSortbySortby) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchSortbySortby) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchSortbySortby) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchSortbyWithcount Incomplete

func (c FtSearchSortbyWithcount) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchSortbyWithcount) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchSortbyWithcount) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchSortbyWithcount) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchSortbyWithcount) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchSortbyWithcount) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchSortbyWithcount) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchSortbyWithcount) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchSortbyWithcount) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchSortbyWithcount) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchSummarizeFieldsField Incomplete

func (c FtSearchSummarizeFieldsField) Field(field ...string) FtSearchSummarizeFieldsField {
	c.cs.s = append(c.cs.s, field...)
	return c
}

func (c FtSearchSummarizeFieldsField) Frags(num int64) FtSearchSummarizeFrags {
	c.cs.s = append(c.cs.s, "FRAGS", strconv.FormatInt(num, 10))
	return (FtSearchSummarizeFrags)(c)
}

func (c FtSearchSummarizeFieldsField) Len(fragsize int64) FtSearchSummarizeLen {
	c.cs.s = append(c.cs.s, "LEN", strconv.FormatInt(fragsize, 10))
	return (FtSearchSummarizeLen)(c)
}

func (c FtSearchSummarizeFieldsField) Separator(separator string) FtSearchSummarizeSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtSearchSummarizeSeparator)(c)
}

func (c FtSearchSummarizeFieldsField) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchSummarizeFieldsField) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchSummarizeFieldsField) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchSummarizeFieldsField) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchSummarizeFieldsField) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchSummarizeFieldsField) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchSummarizeFieldsField) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchSummarizeFieldsField) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchSummarizeFieldsField) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchSummarizeFieldsField) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchSummarizeFieldsField) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchSummarizeFieldsField) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchSummarizeFieldsField) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchSummarizeFieldsField) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchSummarizeFieldsField) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchSummarizeFieldsField) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchSummarizeFieldsField) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchSummarizeFieldsField) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchSummarizeFieldsField) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchSummarizeFieldsField) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchSummarizeFieldsFields Incomplete

func (c FtSearchSummarizeFieldsFields) Field(field ...string) FtSearchSummarizeFieldsField {
	c.cs.s = append(c.cs.s, field...)
	return (FtSearchSummarizeFieldsField)(c)
}

type FtSearchSummarizeFrags Incomplete

func (c FtSearchSummarizeFrags) Len(fragsize int64) FtSearchSummarizeLen {
	c.cs.s = append(c.cs.s, "LEN", strconv.FormatInt(fragsize, 10))
	return (FtSearchSummarizeLen)(c)
}

func (c FtSearchSummarizeFrags) Separator(separator string) FtSearchSummarizeSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtSearchSummarizeSeparator)(c)
}

func (c FtSearchSummarizeFrags) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchSummarizeFrags) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchSummarizeFrags) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchSummarizeFrags) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchSummarizeFrags) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchSummarizeFrags) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchSummarizeFrags) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchSummarizeFrags) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchSummarizeFrags) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchSummarizeFrags) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchSummarizeFrags) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchSummarizeFrags) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchSummarizeFrags) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchSummarizeFrags) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchSummarizeFrags) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchSummarizeFrags) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchSummarizeFrags) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchSummarizeFrags) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchSummarizeFrags) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchSummarizeFrags) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchSummarizeLen Incomplete

func (c FtSearchSummarizeLen) Separator(separator string) FtSearchSummarizeSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtSearchSummarizeSeparator)(c)
}

func (c FtSearchSummarizeLen) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchSummarizeLen) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchSummarizeLen) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchSummarizeLen) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchSummarizeLen) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchSummarizeLen) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchSummarizeLen) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchSummarizeLen) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchSummarizeLen) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchSummarizeLen) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchSummarizeLen) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchSummarizeLen) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchSummarizeLen) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchSummarizeLen) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchSummarizeLen) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchSummarizeLen) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchSummarizeLen) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchSummarizeLen) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchSummarizeLen) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchSummarizeLen) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchSummarizeSeparator Incomplete

func (c FtSearchSummarizeSeparator) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchSummarizeSeparator) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchSummarizeSeparator) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchSummarizeSeparator) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchSummarizeSeparator) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchSummarizeSeparator) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchSummarizeSeparator) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchSummarizeSeparator) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchSummarizeSeparator) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchSummarizeSeparator) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchSummarizeSeparator) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchSummarizeSeparator) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchSummarizeSeparator) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchSummarizeSeparator) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchSummarizeSeparator) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchSummarizeSeparator) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchSummarizeSeparator) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchSummarizeSeparator) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchSummarizeSeparator) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchSummarizeSeparator) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchSummarizeSummarize Incomplete

func (c FtSearchSummarizeSummarize) Fields(count string) FtSearchSummarizeFieldsFields {
	c.cs.s = append(c.cs.s, "FIELDS", count)
	return (FtSearchSummarizeFieldsFields)(c)
}

func (c FtSearchSummarizeSummarize) Frags(num int64) FtSearchSummarizeFrags {
	c.cs.s = append(c.cs.s, "FRAGS", strconv.FormatInt(num, 10))
	return (FtSearchSummarizeFrags)(c)
}

func (c FtSearchSummarizeSummarize) Len(fragsize int64) FtSearchSummarizeLen {
	c.cs.s = append(c.cs.s, "LEN", strconv.FormatInt(fragsize, 10))
	return (FtSearchSummarizeLen)(c)
}

func (c FtSearchSummarizeSummarize) Separator(separator string) FtSearchSummarizeSeparator {
	c.cs.s = append(c.cs.s, "SEPARATOR", separator)
	return (FtSearchSummarizeSeparator)(c)
}

func (c FtSearchSummarizeSummarize) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchSummarizeSummarize) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchSummarizeSummarize) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchSummarizeSummarize) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchSummarizeSummarize) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchSummarizeSummarize) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchSummarizeSummarize) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchSummarizeSummarize) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchSummarizeSummarize) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchSummarizeSummarize) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchSummarizeSummarize) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchSummarizeSummarize) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchSummarizeSummarize) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchSummarizeSummarize) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchSummarizeSummarize) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchSummarizeSummarize) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchSummarizeSummarize) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchSummarizeSummarize) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchSummarizeSummarize) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchSummarizeSummarize) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchTagsInorder Incomplete

func (c FtSearchTagsInorder) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchTagsInorder) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchTagsInorder) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchTagsInorder) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchTagsInorder) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchTagsInorder) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchTagsInorder) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchTagsInorder) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchTagsInorder) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchTagsInorder) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchTagsInorder) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchTagsInorder) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchTagsInorder) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchTagsInorder) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchTagsInorder) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchTagsInorder) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchTimeout Incomplete

func (c FtSearchTimeout) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchTimeout) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchTimeout) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchTimeout) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchTimeout) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchTimeout) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchTimeout) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchTimeout) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchTimeout) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchTimeout) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchTimeout) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchTimeout) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchTimeout) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchTimeout) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchTimeout) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchTimeout) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchTimeout) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchVerbatim Incomplete

func (c FtSearchVerbatim) Nostopwords() FtSearchNostopwords {
	c.cs.s = append(c.cs.s, "NOSTOPWORDS")
	return (FtSearchNostopwords)(c)
}

func (c FtSearchVerbatim) Withscores() FtSearchWithscores {
	c.cs.s = append(c.cs.s, "WITHSCORES")
	return (FtSearchWithscores)(c)
}

func (c FtSearchVerbatim) Withpayloads() FtSearchWithpayloads {
	c.cs.s = append(c.cs.s, "WITHPAYLOADS")
	return (FtSearchWithpayloads)(c)
}

func (c FtSearchVerbatim) Withsortkeys() FtSearchWithsortkeys {
	c.cs.s = append(c.cs.s, "WITHSORTKEYS")
	return (FtSearchWithsortkeys)(c)
}

func (c FtSearchVerbatim) Filter(numericField string) FtSearchFilterFilter {
	c.cs.s = append(c.cs.s, "FILTER", numericField)
	return (FtSearchFilterFilter)(c)
}

func (c FtSearchVerbatim) Geofilter(geoField string) FtSearchGeoFilterGeofilter {
	c.cs.s = append(c.cs.s, "GEOFILTER", geoField)
	return (FtSearchGeoFilterGeofilter)(c)
}

func (c FtSearchVerbatim) Inkeys(count string) FtSearchInKeysInkeys {
	c.cs.s = append(c.cs.s, "INKEYS", count)
	return (FtSearchInKeysInkeys)(c)
}

func (c FtSearchVerbatim) Infields(count string) FtSearchInFieldsInfields {
	c.cs.s = append(c.cs.s, "INFIELDS", count)
	return (FtSearchInFieldsInfields)(c)
}

func (c FtSearchVerbatim) Return(count string) FtSearchReturnReturn {
	c.cs.s = append(c.cs.s, "RETURN", count)
	return (FtSearchReturnReturn)(c)
}

func (c FtSearchVerbatim) Summarize() FtSearchSummarizeSummarize {
	c.cs.s = append(c.cs.s, "SUMMARIZE")
	return (FtSearchSummarizeSummarize)(c)
}

func (c FtSearchVerbatim) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchVerbatim) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchVerbatim) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchVerbatim) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchVerbatim) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchVerbatim) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchVerbatim) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchVerbatim) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchVerbatim) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchVerbatim) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchVerbatim) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchVerbatim) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchVerbatim) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchVerbatim) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchVerbatim) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchVerbatim) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchVerbatim) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchVerbatim) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchVerbatim) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchVerbatim) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchWithpayloads Incomplete

func (c FtSearchWithpayloads) Withsortkeys() FtSearchWithsortkeys {
	c.cs.s = append(c.cs.s, "WITHSORTKEYS")
	return (FtSearchWithsortkeys)(c)
}

func (c FtSearchWithpayloads) Filter(numericField string) FtSearchFilterFilter {
	c.cs.s = append(c.cs.s, "FILTER", numericField)
	return (FtSearchFilterFilter)(c)
}

func (c FtSearchWithpayloads) Geofilter(geoField string) FtSearchGeoFilterGeofilter {
	c.cs.s = append(c.cs.s, "GEOFILTER", geoField)
	return (FtSearchGeoFilterGeofilter)(c)
}

func (c FtSearchWithpayloads) Inkeys(count string) FtSearchInKeysInkeys {
	c.cs.s = append(c.cs.s, "INKEYS", count)
	return (FtSearchInKeysInkeys)(c)
}

func (c FtSearchWithpayloads) Infields(count string) FtSearchInFieldsInfields {
	c.cs.s = append(c.cs.s, "INFIELDS", count)
	return (FtSearchInFieldsInfields)(c)
}

func (c FtSearchWithpayloads) Return(count string) FtSearchReturnReturn {
	c.cs.s = append(c.cs.s, "RETURN", count)
	return (FtSearchReturnReturn)(c)
}

func (c FtSearchWithpayloads) Summarize() FtSearchSummarizeSummarize {
	c.cs.s = append(c.cs.s, "SUMMARIZE")
	return (FtSearchSummarizeSummarize)(c)
}

func (c FtSearchWithpayloads) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchWithpayloads) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchWithpayloads) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchWithpayloads) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchWithpayloads) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchWithpayloads) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchWithpayloads) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchWithpayloads) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchWithpayloads) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchWithpayloads) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchWithpayloads) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchWithpayloads) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchWithpayloads) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchWithpayloads) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchWithpayloads) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchWithpayloads) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchWithpayloads) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchWithpayloads) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchWithpayloads) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchWithpayloads) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchWithscores Incomplete

func (c FtSearchWithscores) Withpayloads() FtSearchWithpayloads {
	c.cs.s = append(c.cs.s, "WITHPAYLOADS")
	return (FtSearchWithpayloads)(c)
}

func (c FtSearchWithscores) Withsortkeys() FtSearchWithsortkeys {
	c.cs.s = append(c.cs.s, "WITHSORTKEYS")
	return (FtSearchWithsortkeys)(c)
}

func (c FtSearchWithscores) Filter(numericField string) FtSearchFilterFilter {
	c.cs.s = append(c.cs.s, "FILTER", numericField)
	return (FtSearchFilterFilter)(c)
}

func (c FtSearchWithscores) Geofilter(geoField string) FtSearchGeoFilterGeofilter {
	c.cs.s = append(c.cs.s, "GEOFILTER", geoField)
	return (FtSearchGeoFilterGeofilter)(c)
}

func (c FtSearchWithscores) Inkeys(count string) FtSearchInKeysInkeys {
	c.cs.s = append(c.cs.s, "INKEYS", count)
	return (FtSearchInKeysInkeys)(c)
}

func (c FtSearchWithscores) Infields(count string) FtSearchInFieldsInfields {
	c.cs.s = append(c.cs.s, "INFIELDS", count)
	return (FtSearchInFieldsInfields)(c)
}

func (c FtSearchWithscores) Return(count string) FtSearchReturnReturn {
	c.cs.s = append(c.cs.s, "RETURN", count)
	return (FtSearchReturnReturn)(c)
}

func (c FtSearchWithscores) Summarize() FtSearchSummarizeSummarize {
	c.cs.s = append(c.cs.s, "SUMMARIZE")
	return (FtSearchSummarizeSummarize)(c)
}

func (c FtSearchWithscores) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchWithscores) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchWithscores) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchWithscores) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchWithscores) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchWithscores) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchWithscores) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchWithscores) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchWithscores) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchWithscores) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchWithscores) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchWithscores) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchWithscores) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchWithscores) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchWithscores) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchWithscores) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchWithscores) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchWithscores) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchWithscores) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchWithscores) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSearchWithsortkeys Incomplete

func (c FtSearchWithsortkeys) Filter(numericField string) FtSearchFilterFilter {
	c.cs.s = append(c.cs.s, "FILTER", numericField)
	return (FtSearchFilterFilter)(c)
}

func (c FtSearchWithsortkeys) Geofilter(geoField string) FtSearchGeoFilterGeofilter {
	c.cs.s = append(c.cs.s, "GEOFILTER", geoField)
	return (FtSearchGeoFilterGeofilter)(c)
}

func (c FtSearchWithsortkeys) Inkeys(count string) FtSearchInKeysInkeys {
	c.cs.s = append(c.cs.s, "INKEYS", count)
	return (FtSearchInKeysInkeys)(c)
}

func (c FtSearchWithsortkeys) Infields(count string) FtSearchInFieldsInfields {
	c.cs.s = append(c.cs.s, "INFIELDS", count)
	return (FtSearchInFieldsInfields)(c)
}

func (c FtSearchWithsortkeys) Return(count string) FtSearchReturnReturn {
	c.cs.s = append(c.cs.s, "RETURN", count)
	return (FtSearchReturnReturn)(c)
}

func (c FtSearchWithsortkeys) Summarize() FtSearchSummarizeSummarize {
	c.cs.s = append(c.cs.s, "SUMMARIZE")
	return (FtSearchSummarizeSummarize)(c)
}

func (c FtSearchWithsortkeys) Highlight() FtSearchHighlightHighlight {
	c.cs.s = append(c.cs.s, "HIGHLIGHT")
	return (FtSearchHighlightHighlight)(c)
}

func (c FtSearchWithsortkeys) Slop(slop int64) FtSearchSlop {
	c.cs.s = append(c.cs.s, "SLOP", strconv.FormatInt(slop, 10))
	return (FtSearchSlop)(c)
}

func (c FtSearchWithsortkeys) Timeout(timeout int64) FtSearchTimeout {
	c.cs.s = append(c.cs.s, "TIMEOUT", strconv.FormatInt(timeout, 10))
	return (FtSearchTimeout)(c)
}

func (c FtSearchWithsortkeys) Inorder() FtSearchTagsInorder {
	c.cs.s = append(c.cs.s, "INORDER")
	return (FtSearchTagsInorder)(c)
}

func (c FtSearchWithsortkeys) Language(language string) FtSearchLanguage {
	c.cs.s = append(c.cs.s, "LANGUAGE", language)
	return (FtSearchLanguage)(c)
}

func (c FtSearchWithsortkeys) Expander(expander string) FtSearchExpander {
	c.cs.s = append(c.cs.s, "EXPANDER", expander)
	return (FtSearchExpander)(c)
}

func (c FtSearchWithsortkeys) Scorer(scorer string) FtSearchScorer {
	c.cs.s = append(c.cs.s, "SCORER", scorer)
	return (FtSearchScorer)(c)
}

func (c FtSearchWithsortkeys) Explainscore() FtSearchExplainscore {
	c.cs.s = append(c.cs.s, "EXPLAINSCORE")
	return (FtSearchExplainscore)(c)
}

func (c FtSearchWithsortkeys) Payload(payload string) FtSearchPayload {
	c.cs.s = append(c.cs.s, "PAYLOAD", payload)
	return (FtSearchPayload)(c)
}

func (c FtSearchWithsortkeys) Sortby(sortby string) FtSearchSortbySortby {
	c.cs.s = append(c.cs.s, "SORTBY", sortby)
	return (FtSearchSortbySortby)(c)
}

func (c FtSearchWithsortkeys) Limit() FtSearchLimitLimit {
	c.cs.s = append(c.cs.s, "LIMIT")
	return (FtSearchLimitLimit)(c)
}

func (c FtSearchWithsortkeys) Params() FtSearchParamsParams {
	c.cs.s = append(c.cs.s, "PARAMS")
	return (FtSearchParamsParams)(c)
}

func (c FtSearchWithsortkeys) Dialect(dialect int64) FtSearchDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSearchDialect)(c)
}

func (c FtSearchWithsortkeys) Allshards() FtSearchShardPolicyAllshards {
	c.cs.s = append(c.cs.s, "ALLSHARDS")
	return (FtSearchShardPolicyAllshards)(c)
}

func (c FtSearchWithsortkeys) Someshards() FtSearchShardPolicySomeshards {
	c.cs.s = append(c.cs.s, "SOMESHARDS")
	return (FtSearchShardPolicySomeshards)(c)
}

func (c FtSearchWithsortkeys) Consistent() FtSearchConsistencyConsistent {
	c.cs.s = append(c.cs.s, "CONSISTENT")
	return (FtSearchConsistencyConsistent)(c)
}

func (c FtSearchWithsortkeys) Inconsistent() FtSearchConsistencyInconsistent {
	c.cs.s = append(c.cs.s, "INCONSISTENT")
	return (FtSearchConsistencyInconsistent)(c)
}

func (c FtSearchWithsortkeys) Localonly() FtSearchLocalonly {
	c.cs.s = append(c.cs.s, "LOCALONLY")
	return (FtSearchLocalonly)(c)
}

func (c FtSearchWithsortkeys) Withcursor() FtSearchCursorWithcursor {
	c.cs.s = append(c.cs.s, "WITHCURSOR")
	return (FtSearchCursorWithcursor)(c)
}

func (c FtSearchWithsortkeys) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSpellcheck Incomplete

func (b Builder) FtSpellcheck() (c FtSpellcheck) {
	c = FtSpellcheck{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.SPELLCHECK")
	return c
}

func (c FtSpellcheck) Index(index string) FtSpellcheckIndex {
	c.cs.s = append(c.cs.s, index)
	return (FtSpellcheckIndex)(c)
}

type FtSpellcheckDialect Incomplete

func (c FtSpellcheckDialect) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSpellcheckDistance Incomplete

func (c FtSpellcheckDistance) TermsInclude() FtSpellcheckTermsTermsInclude {
	c.cs.s = append(c.cs.s, "TERMS", "INCLUDE")
	return (FtSpellcheckTermsTermsInclude)(c)
}

func (c FtSpellcheckDistance) TermsExclude() FtSpellcheckTermsTermsExclude {
	c.cs.s = append(c.cs.s, "TERMS", "EXCLUDE")
	return (FtSpellcheckTermsTermsExclude)(c)
}

func (c FtSpellcheckDistance) Dialect(dialect int64) FtSpellcheckDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSpellcheckDialect)(c)
}

func (c FtSpellcheckDistance) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSpellcheckIndex Incomplete

func (c FtSpellcheckIndex) Query(query string) FtSpellcheckQuery {
	c.cs.s = append(c.cs.s, query)
	return (FtSpellcheckQuery)(c)
}

type FtSpellcheckQuery Incomplete

func (c FtSpellcheckQuery) Distance(distance int64) FtSpellcheckDistance {
	c.cs.s = append(c.cs.s, "DISTANCE", strconv.FormatInt(distance, 10))
	return (FtSpellcheckDistance)(c)
}

func (c FtSpellcheckQuery) TermsInclude() FtSpellcheckTermsTermsInclude {
	c.cs.s = append(c.cs.s, "TERMS", "INCLUDE")
	return (FtSpellcheckTermsTermsInclude)(c)
}

func (c FtSpellcheckQuery) TermsExclude() FtSpellcheckTermsTermsExclude {
	c.cs.s = append(c.cs.s, "TERMS", "EXCLUDE")
	return (FtSpellcheckTermsTermsExclude)(c)
}

func (c FtSpellcheckQuery) Dialect(dialect int64) FtSpellcheckDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSpellcheckDialect)(c)
}

func (c FtSpellcheckQuery) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSpellcheckTermsDictionary Incomplete

func (c FtSpellcheckTermsDictionary) Terms(terms ...string) FtSpellcheckTermsTerms {
	c.cs.s = append(c.cs.s, terms...)
	return (FtSpellcheckTermsTerms)(c)
}

func (c FtSpellcheckTermsDictionary) Dialect(dialect int64) FtSpellcheckDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSpellcheckDialect)(c)
}

func (c FtSpellcheckTermsDictionary) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSpellcheckTermsTerms Incomplete

func (c FtSpellcheckTermsTerms) Terms(terms ...string) FtSpellcheckTermsTerms {
	c.cs.s = append(c.cs.s, terms...)
	return c
}

func (c FtSpellcheckTermsTerms) Dialect(dialect int64) FtSpellcheckDialect {
	c.cs.s = append(c.cs.s, "DIALECT", strconv.FormatInt(dialect, 10))
	return (FtSpellcheckDialect)(c)
}

func (c FtSpellcheckTermsTerms) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSpellcheckTermsTermsExclude Incomplete

func (c FtSpellcheckTermsTermsExclude) Dictionary(dictionary string) FtSpellcheckTermsDictionary {
	c.cs.s = append(c.cs.s, dictionary)
	return (FtSpellcheckTermsDictionary)(c)
}

type FtSpellcheckTermsTermsInclude Incomplete

func (c FtSpellcheckTermsTermsInclude) Dictionary(dictionary string) FtSpellcheckTermsDictionary {
	c.cs.s = append(c.cs.s, dictionary)
	return (FtSpellcheckTermsDictionary)(c)
}

type FtSyndump Incomplete

func (b Builder) FtSyndump() (c FtSyndump) {
	c = FtSyndump{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.SYNDUMP")
	return c
}

func (c FtSyndump) Index(index string) FtSyndumpIndex {
	c.cs.s = append(c.cs.s, index)
	return (FtSyndumpIndex)(c)
}

type FtSyndumpIndex Incomplete

func (c FtSyndumpIndex) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtSynupdate Incomplete

func (b Builder) FtSynupdate() (c FtSynupdate) {
	c = FtSynupdate{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.SYNUPDATE")
	return c
}

func (c FtSynupdate) Index(index string) FtSynupdateIndex {
	c.cs.s = append(c.cs.s, index)
	return (FtSynupdateIndex)(c)
}

type FtSynupdateIndex Incomplete

func (c FtSynupdateIndex) SynonymGroupId(synonymGroupId string) FtSynupdateSynonymGroupId {
	c.cs.s = append(c.cs.s, synonymGroupId)
	return (FtSynupdateSynonymGroupId)(c)
}

type FtSynupdateSkipinitialscan Incomplete

func (c FtSynupdateSkipinitialscan) Term(term ...string) FtSynupdateTerm {
	c.cs.s = append(c.cs.s, term...)
	return (FtSynupdateTerm)(c)
}

type FtSynupdateSynonymGroupId Incomplete

func (c FtSynupdateSynonymGroupId) Skipinitialscan() FtSynupdateSkipinitialscan {
	c.cs.s = append(c.cs.s, "SKIPINITIALSCAN")
	return (FtSynupdateSkipinitialscan)(c)
}

func (c FtSynupdateSynonymGroupId) Term(term ...string) FtSynupdateTerm {
	c.cs.s = append(c.cs.s, term...)
	return (FtSynupdateTerm)(c)
}

type FtSynupdateTerm Incomplete

func (c FtSynupdateTerm) Term(term ...string) FtSynupdateTerm {
	c.cs.s = append(c.cs.s, term...)
	return c
}

func (c FtSynupdateTerm) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtTagvals Incomplete

func (b Builder) FtTagvals() (c FtTagvals) {
	c = FtTagvals{cs: get(), ks: b.ks}
	c.cs.s = append(c.cs.s, "FT.TAGVALS")
	return c
}

func (c FtTagvals) Index(index string) FtTagvalsIndex {
	c.cs.s = append(c.cs.s, index)
	return (FtTagvalsIndex)(c)
}

type FtTagvalsFieldName Incomplete

func (c FtTagvalsFieldName) Build() Completed {
	c.cs.Build()
	return Completed{cs: c.cs, cf: uint16(c.cf), ks: c.ks}
}

type FtTagvalsIndex Incomplete

func (c FtTagvalsIndex) FieldName(fieldName string) FtTagvalsFieldName {
	c.cs.s = append(c.cs.s, fieldName)
	return (FtTagvalsFieldName)(c)
}
