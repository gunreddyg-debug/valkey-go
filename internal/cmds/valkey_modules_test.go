package cmds

import (
	"reflect"
	"strings"
	"testing"
)

func assertBuilderType[T any](v T) T { return v }

func TestValkeyModuleBuildersAndFlags(t *testing.T) {
	b := NewBuilder(InitSlot)

	t.Run("BF.CARD read-only and cacheable", func(t *testing.T) {
		cmd := b.BfCard().Key("bf:k").Build()
		if !reflect.DeepEqual(cmd.Commands(), []string{"BF.CARD", "bf:k"}) {
			t.Fatalf("unexpected commands: %v", cmd.Commands())
		}
		if !cmd.IsReadOnly() || !cmd.IsRetryable() || cmd.IsWrite() {
			t.Fatalf("BF.CARD flags: readonly=%v retryable=%v write=%v", cmd.IsReadOnly(), cmd.IsRetryable(), cmd.IsWrite())
		}
		cc := b.BfCard().Key("bf:k").Cache()
		k, ck := CacheKey(cc)
		if k != "bf:k" || ck == "" {
			t.Fatalf("unexpected CacheKey: key=%q cmd=%q", k, ck)
		}
	})

	t.Run("BF.INFO extended options and backwards-compatible ITEMS", func(t *testing.T) {
		cases := []struct {
			name string
			cmd  Completed
			cc   Cacheable
			want []string
		}{
			{"ERROR", b.BfInfo().Key("bf:k").Error().Build(), b.BfInfo().Key("bf:k").Error().Cache(), []string{"BF.INFO", "bf:k", "ERROR"}},
			{"TIGHTENING", b.BfInfo().Key("bf:k").Tightening().Build(), b.BfInfo().Key("bf:k").Tightening().Cache(), []string{"BF.INFO", "bf:k", "TIGHTENING"}},
			{"MAXSCALEDCAPACITY", b.BfInfo().Key("bf:k").Maxscaledcapacity().Build(), b.BfInfo().Key("bf:k").Maxscaledcapacity().Cache(), []string{"BF.INFO", "bf:k", "MAXSCALEDCAPACITY"}},
			{"ITEMS", b.BfInfo().Key("bf:k").Items().Build(), b.BfInfo().Key("bf:k").Items().Cache(), []string{"BF.INFO", "bf:k", "ITEMS"}},
		}
		seen := make(map[string]struct{}, len(cases))
		for _, tc := range cases {
			if !reflect.DeepEqual(tc.cmd.Commands(), tc.want) {
				t.Fatalf("%s: got %v, want %v", tc.name, tc.cmd.Commands(), tc.want)
			}
			if !tc.cmd.IsReadOnly() {
				t.Fatalf("%s: expected read-only", tc.name)
			}
			k, ck := CacheKey(tc.cc)
			if k != "bf:k" {
				t.Fatalf("%s: unexpected cache key %q", tc.name, k)
			}
			if _, dup := seen[ck]; dup {
				t.Fatalf("%s: duplicate cache key %q", tc.name, ck)
			}
			seen[ck] = struct{}{}
		}
	})

	t.Run("BF.INSERT SEED TIGHTENING VALIDATESCALETO and optional ITEMS", func(t *testing.T) {
		seed := strings.Repeat("s", 32)

		// Without ITEMS (creates filter only).
		noItems := b.BfInsert().Key("bf:k").Capacity(100).Error(0.01).Expansion(2).Seed(seed).Tightening(0.5).Validatescaleto(1000).Build()
		wantNoItems := []string{"BF.INSERT", "bf:k", "CAPACITY", "100", "ERROR", "0.01", "EXPANSION", "2", "SEED", seed, "TIGHTENING", "0.5", "VALIDATESCALETO", "1000"}
		if !reflect.DeepEqual(noItems.Commands(), wantNoItems) {
			t.Fatalf("without ITEMS: got %v, want %v", noItems.Commands(), wantNoItems)
		}

		// Minimal without ITEMS.
		bare := b.BfInsert().Key("bf:k").Build()
		if !reflect.DeepEqual(bare.Commands(), []string{"BF.INSERT", "bf:k"}) {
			t.Fatalf("bare BF.INSERT: got %v", bare.Commands())
		}

		// With ITEMS preserving BfInsertItem type compatibility.
		itemBuilder := assertBuilderType[BfInsertItem](b.BfInsert().Key("bf:k").Seed(seed).Tightening(0.5).Nocreate().Nonscaling().Items().Item("a", "b"))
		withItems := itemBuilder.Build()
		wantWithItems := []string{"BF.INSERT", "bf:k", "SEED", seed, "TIGHTENING", "0.5", "NOCREATE", "NONSCALING", "ITEMS", "a", "b"}
		if !reflect.DeepEqual(withItems.Commands(), wantWithItems) {
			t.Fatalf("with ITEMS: got %v, want %v", withItems.Commands(), wantWithItems)
		}
	})

	t.Run("JSON.DEBUG DEPTH and FIELDS", func(t *testing.T) {
		depth := b.JsonDebugDepth().Key("j:k").Build()
		if !reflect.DeepEqual(depth.Commands(), []string{"JSON.DEBUG", "DEPTH", "j:k"}) {
			t.Fatalf("JSON.DEBUG DEPTH: got %v", depth.Commands())
		}
		if !depth.IsReadOnly() || !depth.IsRetryable() || depth.IsWrite() {
			t.Fatalf("JSON.DEBUG DEPTH flags: readonly=%v retryable=%v write=%v", depth.IsReadOnly(), depth.IsRetryable(), depth.IsWrite())
		}

		fieldsDefault := b.JsonDebugFields().Key("j:k").Build()
		if !reflect.DeepEqual(fieldsDefault.Commands(), []string{"JSON.DEBUG", "FIELDS", "j:k"}) {
			t.Fatalf("JSON.DEBUG FIELDS default: got %v", fieldsDefault.Commands())
		}
		if !fieldsDefault.IsReadOnly() {
			t.Fatalf("JSON.DEBUG FIELDS expected read-only")
		}

		fieldsPath := b.JsonDebugFields().Key("j:k").Path("$.a").Build()
		if !reflect.DeepEqual(fieldsPath.Commands(), []string{"JSON.DEBUG", "FIELDS", "j:k", "$.a"}) {
			t.Fatalf("JSON.DEBUG FIELDS path: got %v", fieldsPath.Commands())
		}
	})

	t.Run("FT.CREATE Valkey search 1.2 options", func(t *testing.T) {
		cmd := b.FtCreate().Index("idx").OnHash().Prefix(1).Prefix("doc:").
			Withoffsets().Punctuation(".,!").Minstemsize(3).Nostem().Nostopwords().
			Schema().FieldName("body").Text().Nosuffixtrie().Build()
		want := []string{
			"FT.CREATE", "idx", "ON", "HASH", "PREFIX", "1", "doc:",
			"WITHOFFSETS", "PUNCTUATION", ".,!", "MINSTEMSIZE", "3", "NOSTEM", "NOSTOPWORDS",
			"SCHEMA", "body", "TEXT", "NOSUFFIXTRIE",
		}
		if !reflect.DeepEqual(cmd.Commands(), want) {
			t.Fatalf("FT.CREATE: got %v, want %v", cmd.Commands(), want)
		}
	})

	t.Run("FT.INFO scope, shard policy, consistency, and read-only", func(t *testing.T) {
		cases := []struct {
			cmd  Completed
			want []string
		}{
			{b.FtInfo().Index("idx").Build(), []string{"FT.INFO", "idx"}},
			{b.FtInfo().Index("idx").Local().Allshards().Consistent().Build(), []string{"FT.INFO", "idx", "LOCAL", "ALLSHARDS", "CONSISTENT"}},
			{b.FtInfo().Index("idx").Primary().Someshards().Inconsistent().Build(), []string{"FT.INFO", "idx", "PRIMARY", "SOMESHARDS", "INCONSISTENT"}},
			{b.FtInfo().Index("idx").Cluster().Allshards().Inconsistent().Build(), []string{"FT.INFO", "idx", "CLUSTER", "ALLSHARDS", "INCONSISTENT"}},
		}
		for _, tc := range cases {
			if !reflect.DeepEqual(tc.cmd.Commands(), tc.want) {
				t.Fatalf("FT.INFO: got %v, want %v", tc.cmd.Commands(), tc.want)
			}
			if !tc.cmd.IsReadOnly() || tc.cmd.IsWrite() {
				t.Fatalf("FT.INFO expected read-only: %v", tc.want)
			}
		}
	})

	t.Run("FT.SEARCH cluster flags, LOCALONLY, and WITHCURSOR", func(t *testing.T) {
		cmd := b.FtSearch().Index("idx").Query("*").Limit().OffsetNum(0, 10).Dialect(2).
			Someshards().Inconsistent().Localonly().Withcursor().Count(5).Maxidle(30000).Build()
		want := []string{
			"FT.SEARCH", "idx", "*", "LIMIT", "0", "10", "DIALECT", "2",
			"SOMESHARDS", "INCONSISTENT", "LOCALONLY", "WITHCURSOR", "COUNT", "5", "MAXIDLE", "30000",
		}
		if !reflect.DeepEqual(cmd.Commands(), want) {
			t.Fatalf("FT.SEARCH: got %v, want %v", cmd.Commands(), want)
		}
		if !cmd.IsReadOnly() {
			t.Fatalf("FT.SEARCH expected read-only")
		}

		cmd2 := b.FtSearch().Index("idx").Query("hello").Allshards().Consistent().Withcursor().Build()
		want2 := []string{"FT.SEARCH", "idx", "hello", "ALLSHARDS", "CONSISTENT", "WITHCURSOR"}
		if !reflect.DeepEqual(cmd2.Commands(), want2) {
			t.Fatalf("FT.SEARCH allshards: got %v, want %v", cmd2.Commands(), want2)
		}
	})

	t.Run("FT.AGGREGATE INORDER SLOP and LOAD AS", func(t *testing.T) {
		// Variadic backwards compatibility check.
		loadBuilder := assertBuilderType[FtAggregateOpLoadLoad](b.FtAggregate().Index("idx").Query("hello world").Inorder().Slop(2).Load(2))
		compat := loadBuilder.Field("@a", "@b").Build()
		wantCompat := []string{"FT.AGGREGATE", "idx", "hello world", "INORDER", "SLOP", "2", "LOAD", "2", "@a", "@b"}
		if !reflect.DeepEqual(compat.Commands(), wantCompat) {
			t.Fatalf("FT.AGGREGATE compat: got %v, want %v", compat.Commands(), wantCompat)
		}

		// LOAD with AS alias.
		aliased := b.FtAggregate().Index("idx").Query("hello world").Inorder().Slop(1).
			Load(4).Field("@a").As("alpha").Field("@b").Build()
		wantAliased := []string{"FT.AGGREGATE", "idx", "hello world", "INORDER", "SLOP", "1", "LOAD", "4", "@a", "AS", "alpha", "@b"}
		if !reflect.DeepEqual(aliased.Commands(), wantAliased) {
			t.Fatalf("FT.AGGREGATE LOAD AS: got %v, want %v", aliased.Commands(), wantAliased)
		}
	})

	t.Run("FT.HYBRID RRF LINEAR FUNCTION VSIM filters and aggregate pipeline", func(t *testing.T) {
		rrf := b.FtHybrid().Index("idx").
			Search("shoes").Scorer("BM25STD").YieldScoreAs("txt_score").
			Vsim("@vec").Param("$v").Knn(4).K(10).EfRuntime(50).
			FilterCount(5).Expression("@cat:{run}").Policy().Batches().BatchSize(32).
			YieldScoreAs("vec_score").
			Combine().Rrf(6).Constant(60).Window(20).YieldScoreAs("score").
			Localonly().Timeout(5000).
			Load(3).Field("@title").As("t").
			Apply("@score * 100").As("pct").
			Filter("@pct > 1").
			Sortby(2).Property("@pct").Desc().
			Limit().OffsetNum(0, 5).
			Withcursor().Count(2).Maxidle(10000).
			Params().Nargs(2).NameValue().NameValue("v", "blob").
			Dialect(2).Build()
		wantRRF := []string{
			"FT.HYBRID", "idx",
			"SEARCH", "shoes", "SCORER", "BM25STD", "YIELD_SCORE_AS", "txt_score",
			"VSIM", "@vec", "$v", "KNN", "4", "K", "10", "EF_RUNTIME", "50",
			"FILTER", "5", "@cat:{run}", "POLICY", "BATCHES", "BATCH_SIZE", "32",
			"YIELD_SCORE_AS", "vec_score",
			"COMBINE", "RRF", "6", "CONSTANT", "60", "WINDOW", "20", "YIELD_SCORE_AS", "score",
			"LOCALONLY", "TIMEOUT", "5000",
			"LOAD", "3", "@title", "AS", "t",
			"APPLY", "@score * 100", "AS", "pct",
			"FILTER", "@pct > 1",
			"SORTBY", "2", "@pct", "DESC",
			"LIMIT", "0", "5",
			"WITHCURSOR", "COUNT", "2", "MAXIDLE", "10000",
			"PARAMS", "2", "v", "blob",
			"DIALECT", "2",
		}
		if !reflect.DeepEqual(rrf.Commands(), wantRRF) {
			t.Fatalf("FT.HYBRID RRF:\ngot:  %v\nwant: %v", rrf.Commands(), wantRRF)
		}
		if !rrf.IsReadOnly() || !rrf.IsRetryable() || rrf.IsWrite() {
			t.Fatalf("FT.HYBRID flags: readonly=%v retryable=%v write=%v", rrf.IsReadOnly(), rrf.IsRetryable(), rrf.IsWrite())
		}

		linear := b.FtHybrid().Index("idx").
			Search("shoes").
			Vsim("@vec").Param("$v").Filter("@cat:{run}").
			Combine().Linear(4).Alpha(0.3).Beta(0.7).
			Params().Nargs(2).NameValue().NameValue("v", "blob").Build()
		wantLinear := []string{
			"FT.HYBRID", "idx",
			"SEARCH", "shoes",
			"VSIM", "@vec", "$v", "FILTER", "@cat:{run}",
			"COMBINE", "LINEAR", "4", "ALPHA", "0.3", "BETA", "0.7",
			"PARAMS", "2", "v", "blob",
		}
		if !reflect.DeepEqual(linear.Commands(), wantLinear) {
			t.Fatalf("FT.HYBRID LINEAR: got %v, want %v", linear.Commands(), wantLinear)
		}

		fn := b.FtHybrid().Index("idx").
			Search("shoes").YieldScoreAs("s").
			Vsim("@vec").Param("$v").FilterCount(3).Expression("@cat:{run}").Policy().Adhoc().YieldScoreAs("v").
			Combine().Function(4).Expr("@s + @v").Window(10).
			LoadAll().
			Groupby(1).Property("@cat").Reduce("COUNT").Nargs(0).As("cnt").
			Params().Nargs(2).NameValue().NameValue("v", "blob").Build()
		wantFn := []string{
			"FT.HYBRID", "idx",
			"SEARCH", "shoes", "YIELD_SCORE_AS", "s",
			"VSIM", "@vec", "$v", "FILTER", "3", "@cat:{run}", "POLICY", "ADHOC", "YIELD_SCORE_AS", "v",
			"COMBINE", "FUNCTION", "4", "EXPR", "@s + @v", "WINDOW", "10",
			"LOAD", "*",
			"GROUPBY", "1", "@cat", "REDUCE", "COUNT", "0", "AS", "cnt",
			"PARAMS", "2", "v", "blob",
		}
		if !reflect.DeepEqual(fn.Commands(), wantFn) {
			t.Fatalf("FT.HYBRID FUNCTION: got %v, want %v", fn.Commands(), wantFn)
		}
	})
}
