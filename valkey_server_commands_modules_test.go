package valkey

import (
	"context"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func moduleTestKey(t *testing.T, prefix string) string {
	t.Helper()
	return prefix + ":" + strings.ReplaceAll(t.Name(), "/", ":") + ":" + strconv.FormatInt(time.Now().UnixNano(), 36)
}

func waitValkeyBundleReady(t *testing.T, addr string, timeout time.Duration) Client {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var lastErr error
	for {
		c, err := NewClient(ClientOption{
			InitAddress:       []string{addr},
			ConnWriteTimeout:  180 * time.Second,
			PipelineMultiplex: 1,
			BlockingPoolSize:  10,
		})
		if err == nil {
			pingCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			err = c.Do(pingCtx, c.B().Ping().Build()).Error()
			cancel()
			if err == nil {
				return c
			}
			c.Close()
		}
		lastErr = err
		if !time.Now().Before(deadline) {
			t.Fatalf("connect valkey-bundle at %s within %s: %v", addr, timeout, lastErr)
		}
		time.Sleep(250 * time.Millisecond)
	}
}

func TestValkeyModuleCommandsIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	defer ShouldNotLeak(SetupLeakDetection())

	addr := os.Getenv("VALKEY_BUNDLE_ADDR")
	if addr == "" {
		addr = "127.0.0.1:6384"
	}

	client := waitValkeyBundleReady(t, addr, 20*time.Second)
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	cleanupCtx := func() (context.Context, context.CancelFunc) {
		return context.WithTimeout(context.Background(), 5*time.Second)
	}

	t.Run("valkey-bloom", func(t *testing.T) {
		k := moduleTestKey(t, "bf")
		t.Cleanup(func() {
			cctx, ccancel := cleanupCtx()
			defer ccancel()
			_ = client.Do(cctx, client.B().Del().Key(k).Build()).Error()
		})

		seed := strings.Repeat("a", 32)

		// BF.INSERT without ITEMS creates the scalable filter and returns an empty array.
		res, err := client.Do(ctx, client.B().BfInsert().Key(k).
			Capacity(100).Error(0.01).Expansion(2).Seed(seed).Tightening(0.5).Validatescaleto(1000).
			Build()).AsBoolSlice()
		if err != nil || len(res) != 0 {
			t.Fatalf("BF.INSERT without ITEMS = %v, %v; want [], nil", res, err)
		}

		// Insert items via BF.INSERT with ITEMS.
		added, err := client.Do(ctx, client.B().BfInsert().Key(k).Nocreate().Items().Item("alpha", "beta").Build()).AsBoolSlice()
		if err != nil || len(added) != 2 || !added[0] || !added[1] {
			t.Fatalf("BF.INSERT ITEMS = %v, %v; want [true true], nil", added, err)
		}

		// BF.INFO ERROR, TIGHTENING, MAXSCALEDCAPACITY, and ITEMS.
		errRate, err := client.Do(ctx, client.B().BfInfo().Key(k).Error().Build()).AsFloat64()
		if err != nil || !(errRate > 0 && errRate < 1) {
			t.Fatalf("BF.INFO ERROR = %v, %v; want in (0, 1)", errRate, err)
		}
		tightening, err := client.Do(ctx, client.B().BfInfo().Key(k).Tightening().Build()).AsFloat64()
		if err != nil || tightening != 0.5 {
			t.Fatalf("BF.INFO TIGHTENING = %v, %v; want 0.5", tightening, err)
		}
		maxCap, err := client.Do(ctx, client.B().BfInfo().Key(k).Maxscaledcapacity().Build()).AsInt64()
		if err != nil || maxCap < 1000 {
			t.Fatalf("BF.INFO MAXSCALEDCAPACITY = %v, %v; want >= 1000", maxCap, err)
		}
		items, err := client.Do(ctx, client.B().BfInfo().Key(k).Items().Build()).AsInt64()
		if err != nil || items != 2 {
			t.Fatalf("BF.INFO ITEMS = %v, %v; want 2", items, err)
		}

		// BF.CARD read-only and client-side caching + invalidation.
		cardCmd := client.B().BfCard().Key(k).Build()
		if !cardCmd.IsReadOnly() {
			t.Fatalf("BF.CARD should be marked read-only")
		}
		n, err := client.DoCache(ctx, client.B().BfCard().Key(k).Cache(), time.Minute).AsInt64()
		if err != nil || n != 2 {
			t.Fatalf("BF.CARD initial DoCache = %d, %v; want 2", n, err)
		}
		cached := client.DoCache(ctx, client.B().BfCard().Key(k).Cache(), time.Minute)
		if cn, cerr := cached.AsInt64(); !cached.IsCacheHit() || cerr != nil || cn != 2 {
			t.Fatalf("second BF.CARD cache hit = (hit=%v val=%d err=%v), want (true, 2, nil)", cached.IsCacheHit(), cn, cerr)
		}
		if ok, err := client.Do(ctx, client.B().BfAdd().Key(k).Item("gamma").Build()).AsBool(); err != nil || !ok {
			t.Fatalf("BF.ADD gamma = %v, %v; want true, nil", ok, err)
		}
		var after int64
		var pollErr error
		deadline := time.Now().Add(3 * time.Second)
		for {
			after, pollErr = client.DoCache(ctx, client.B().BfCard().Key(k).Cache(), time.Minute).AsInt64()
			if pollErr != nil {
				t.Fatalf("BF.CARD DoCache during invalidation poll: %v", pollErr)
			}
			if after == 3 || !time.Now().Before(deadline) {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		if after != 3 {
			t.Fatalf("cached BF.CARD was not invalidated after BF.ADD: got %d (err=%v), want 3", after, pollErr)
		}
	})

	t.Run("valkey-json", func(t *testing.T) {
		k := moduleTestKey(t, "json")
		t.Cleanup(func() {
			cctx, ccancel := cleanupCtx()
			defer ccancel()
			_ = client.Do(cctx, client.B().Del().Key(k).Build()).Error()
		})

		if err := client.Do(ctx, client.B().JsonSet().Key(k).Path("$").Value(`{"a":{"b":1,"c":2},"d":3}`).Build()).Error(); err != nil {
			t.Fatalf("JSON.SET: %v", err)
		}

		depthCmd := client.B().JsonDebugDepth().Key(k).Build()
		if !depthCmd.IsReadOnly() {
			t.Fatalf("JSON.DEBUG DEPTH should be read-only")
		}
		depth, err := client.Do(ctx, depthCmd).AsInt64()
		if err != nil || depth < 2 {
			t.Fatalf("JSON.DEBUG DEPTH = %d, %v; want >= 2", depth, err)
		}

		fieldsCmd := client.B().JsonDebugFields().Key(k).Build()
		if !fieldsCmd.IsReadOnly() {
			t.Fatalf("JSON.DEBUG FIELDS should be read-only")
		}
		fields, err := client.Do(ctx, fieldsCmd).AsInt64()
		if err != nil || fields < 3 {
			t.Fatalf("JSON.DEBUG FIELDS (root) = %d, %v; want >= 3", fields, err)
		}

		subFields, err := client.Do(ctx, client.B().JsonDebugFields().Key(k).Path("$.a").Build()).AsIntSlice()
		if err != nil || len(subFields) != 1 || subFields[0] != 2 {
			t.Fatalf("JSON.DEBUG FIELDS $.a = %v, %v; want [2]", subFields, err)
		}

		// Verify valkey-json 1.1.0 JSON.MERGE end-to-end as well.
		if err := client.Do(ctx, client.B().JsonMerge().Key(k).Path("$").Value(`{"a":{"c":20,"e":4},"d":null}`).Build()).Error(); err != nil {
			t.Fatalf("JSON.MERGE: %v", err)
		}
		merged, err := client.Do(ctx, client.B().JsonGet().Key(k).Path("$.a.e").Build()).ToString()
		if err != nil || merged != "[4]" {
			t.Fatalf("JSON.GET after JSON.MERGE = %q, %v; want [4]", merged, err)
		}
	})

	t.Run("valkey-search", func(t *testing.T) {
		idx := moduleTestKey(t, "idx")
		prefix := idx + ":doc:"
		d1, d2 := prefix+"1", prefix+"2"
		t.Cleanup(func() {
			cctx, ccancel := cleanupCtx()
			defer ccancel()
			_ = client.Do(cctx, client.B().FtDropindex().Index(idx).Build()).Error()
			_ = client.Do(cctx, client.B().Del().Key(d1, d2).Build()).Error()
		})

		// FT.CREATE with WITHOFFSETS, PUNCTUATION, MINSTEMSIZE, index-level NOSTEM, NOSTOPWORDS, and NOSUFFIXTRIE.
		err := client.Do(ctx, client.B().FtCreate().Index(idx).OnHash().Prefix(1).Prefix(prefix).
			Withoffsets().Punctuation(".,!").Minstemsize(3).Nostem().Nostopwords().
			Schema().
			FieldName("title").Text().Nosuffixtrie().
			FieldName("cat").Tag().
			FieldName("vec").Vector("HNSW", 6, "TYPE", "FLOAT32", "DIM", "2", "DISTANCE_METRIC", "COSINE").
			Build()).Error()
		if err != nil {
			t.Fatalf("FT.CREATE: %v", err)
		}

		v1 := VectorString32([]float32{1.0, 0.0})
		v2 := VectorString32([]float32{0.8, 0.6})
		if err := client.Do(ctx, client.B().Hset().Key(d1).FieldValue().
			FieldValue("title", "running fast shoes").
			FieldValue("cat", "run").
			FieldValue("vec", v1).Build()).Error(); err != nil {
			t.Fatalf("HSET d1: %v", err)
		}
		if err := client.Do(ctx, client.B().Hset().Key(d2).FieldValue().
			FieldValue("title", "running trail boots").
			FieldValue("cat", "hike").
			FieldValue("vec", v2).Build()).Error(); err != nil {
			t.Fatalf("HSET d2: %v", err)
		}

		// Wait for indexing to finish; fail fast on server errors and assert total == 2.
		var indexed int64
		deadline := time.Now().Add(5 * time.Second)
		for {
			total, _, serr := client.Do(ctx, client.B().FtSearch().Index(idx).Query("*").Build()).AsFtSearch()
			if serr != nil {
				t.Fatalf("FT.SEARCH while waiting for index backfill: %v", serr)
			}
			indexed = total
			if indexed == 2 || !time.Now().Before(deadline) {
				break
			}
			time.Sleep(25 * time.Millisecond)
		}
		if indexed != 2 {
			t.Fatalf("index backfill did not reach 2 documents within 5s: got %d", indexed)
		}

		// FT.INFO LOCAL + shard policy + consistency.
		for _, cmd := range []Completed{
			client.B().FtInfo().Index(idx).Local().Build(),
			client.B().FtInfo().Index(idx).Local().Allshards().Consistent().Build(),
			client.B().FtInfo().Index(idx).Local().Someshards().Inconsistent().Build(),
		} {
			if !cmd.IsReadOnly() {
				t.Fatalf("FT.INFO should be read-only")
			}
			if _, err := client.Do(ctx, cmd).AsMap(); err != nil {
				t.Fatalf("%v: %v", cmd.Commands(), err)
			}
		}
		// PRIMARY / CLUSTER reach coordinator scope validation on standalone (not syntax error).
		for _, cmd := range []Completed{
			client.B().FtInfo().Index(idx).Primary().Build(),
			client.B().FtInfo().Index(idx).Cluster().Build(),
		} {
			err := client.Do(ctx, cmd).Error()
			if err == nil || !strings.Contains(err.Error(), "not valid in this configuration") {
				t.Fatalf("%v on standalone: want configuration error, got %v", cmd.Commands(), err)
			}
		}

		// FT.SEARCH cluster flags, LOCALONLY, and WITHCURSOR.
		total, _, err := client.Do(ctx, client.B().FtSearch().Index(idx).Query("*").
			Allshards().Consistent().Localonly().Build()).AsFtSearch()
		if err != nil || total != 2 {
			t.Fatalf("FT.SEARCH ALLSHARDS CONSISTENT LOCALONLY = %d, %v; want 2", total, err)
		}
		total, _, err = client.Do(ctx, client.B().FtSearch().Index(idx).Query("*").
			Someshards().Inconsistent().Build()).AsFtSearch()
		if err != nil || total != 2 {
			t.Fatalf("FT.SEARCH SOMESHARDS INCONSISTENT = %d, %v; want 2", total, err)
		}

		// FT.SEARCH WITHCURSOR returns [total, docs, cursor_id]; cursorID must be > 0 for 2 docs with COUNT 1.
		arr, err := client.Do(ctx, client.B().FtSearch().Index(idx).Query("*").
			Limit().OffsetNum(0, 2).Withcursor().Count(1).Maxidle(30000).Build()).ToArray()
		if err != nil || len(arr) != 3 {
			t.Fatalf("FT.SEARCH WITHCURSOR = len(%d), %v; want 3-element array", len(arr), err)
		}
		cursorID, err := arr[2].AsInt64()
		if err != nil || cursorID <= 0 {
			t.Fatalf("FT.SEARCH WITHCURSOR cursorID = %d, %v; want > 0", cursorID, err)
		}
		t.Cleanup(func() {
			cctx, ccancel := cleanupCtx()
			defer ccancel()
			_ = client.Do(cctx, client.B().FtCursorDel().Index(idx).CursorId(cursorID).Build()).Error()
		})
		readArr, err := client.Do(ctx, client.B().FtCursorRead().Index(idx).CursorId(cursorID).Count(1).Build()).ToArray()
		if err != nil || len(readArr) != 2 {
			t.Fatalf("FT.CURSOR READ (FT.SEARCH) = len(%d), %v; want 2-element array", len(readArr), err)
		}
		if nextCursor, err := readArr[1].AsInt64(); err != nil || nextCursor != 0 {
			t.Fatalf("FT.CURSOR READ (FT.SEARCH) next cursor = %d, %v; want 0", nextCursor, err)
		}

		// FT.AGGREGATE INORDER, SLOP, and LOAD ... AS alias.
		// Valkey-search 1.3.0 gates FT.AGGREGATE LOAD ... AS on search.emulate-release >= 1.3.0.
		origRel, err := client.Do(ctx, client.B().ConfigGet().Parameter("search.emulate-release").Build()).AsStrMap()
		if err != nil {
			t.Fatalf("CONFIG GET search.emulate-release: %v", err)
		}
		prevRel, ok := origRel["search.emulate-release"]
		if !ok {
			t.Fatalf("CONFIG GET search.emulate-release missing key in %v", origRel)
		}
		t.Cleanup(func() {
			cctx, ccancel := cleanupCtx()
			defer ccancel()
			if err := client.Do(cctx, client.B().ConfigSet().ParameterValue().ParameterValue("search.emulate-release", prevRel).Build()).Error(); err != nil {
				t.Errorf("restore search.emulate-release=%s: %v", prevRel, err)
			}
		})
		if err := client.Do(ctx, client.B().ConfigSet().ParameterValue().ParameterValue("search.emulate-release", "1.3.0").Build()).Error(); err != nil {
			t.Fatalf("CONFIG SET search.emulate-release 1.3.0: %v", err)
		}

		aggTotal, aggDocs, err := client.Do(ctx, client.B().FtAggregate().Index(idx).Query("running shoes").
			Inorder().Slop(1).Load(3).Field("@title").As("doc_title").Build()).AsFtAggregate()
		if err != nil || aggTotal != 1 || len(aggDocs) != 1 || aggDocs[0]["doc_title"] != "running fast shoes" {
			t.Fatalf("FT.AGGREGATE INORDER SLOP LOAD AS = total=%d docs=%v err=%v", aggTotal, aggDocs, err)
		}

		// FT.HYBRID with RRF, LINEAR, FUNCTION, VSIM pre-filters (bare, ADHOC, BATCHES), and WITHCURSOR.
		hybridRRF := client.B().FtHybrid().Index(idx).
			Search("running").Scorer("BM25STD").YieldScoreAs("txt_s").
			Vsim("@vec").Param("$qv").Knn(2).K(2).YieldScoreAs("vec_s").
			Combine().Rrf(4).Constant(60).Window(10).
			Load(3).Field("@title").As("t").
			Limit().OffsetNum(0, 2).
			Params().Nargs(2).NameValue().NameValue("qv", v1).
			Dialect(2).Build()
		if !hybridRRF.IsReadOnly() {
			t.Fatalf("FT.HYBRID should be read-only")
		}
		hTotal, hDocs, err := client.Do(ctx, hybridRRF).AsFtAggregate()
		if err != nil || hTotal == 0 || len(hDocs) == 0 || hDocs[0]["t"] != "running fast shoes" {
			t.Fatalf("FT.HYBRID RRF = total=%d docs=%v err=%v", hTotal, hDocs, err)
		}

		// FT.HYBRID LINEAR with bare VSIM pre-filter.
		_, hLin, err := client.Do(ctx, client.B().FtHybrid().Index(idx).
			Search("running").
			Vsim("@vec").Param("$qv").Filter("@cat:{run}").
			Combine().Linear(4).Alpha(0.4).Beta(0.6).
			Localonly().
			Load(1).Field("@cat").
			Params().Nargs(2).NameValue().NameValue("qv", v1).
			Dialect(2).Build()).AsFtAggregate()
		if err != nil || len(hLin) == 0 || hLin[0]["cat"] != "run" {
			t.Fatalf("FT.HYBRID LINEAR = docs=%v err=%v", hLin, err)
		}

		// FT.HYBRID with 5-token counted VSIM FILTER + POLICY BATCHES BATCH_SIZE.
		_, hBatch, err := client.Do(ctx, client.B().FtHybrid().Index(idx).
			Search("running").
			Vsim("@vec").Param("$qv").FilterCount(5).Expression("@cat:{run}").Policy().Batches().BatchSize(32).
			Load(1).Field("@cat").
			Params().Nargs(2).NameValue().NameValue("qv", v1).
			Dialect(2).Build()).AsFtAggregate()
		if err != nil || len(hBatch) == 0 || hBatch[0]["cat"] != "run" {
			t.Fatalf("FT.HYBRID POLICY BATCHES = docs=%v err=%v", hBatch, err)
		}

		// FT.HYBRID FUNCTION with counted VSIM FILTER POLICY ADHOC + WITHCURSOR (2 matching docs -> non-zero cursor).
		hCursor, hFnTotal, hFnDocs, err := client.Do(ctx, client.B().FtHybrid().Index(idx).
			Search("running").YieldScoreAs("s").
			Vsim("@vec").Param("$qv").FilterCount(3).Expression("*").Policy().Adhoc().YieldScoreAs("v").
			Combine().Function(2).Expr("@s + @v").
			Withcursor().Count(1).Maxidle(30000).
			Params().Nargs(2).NameValue().NameValue("qv", v1).
			Dialect(2).Build()).AsFtAggregateCursor()
		if err != nil || hFnTotal < 1 || len(hFnDocs) != 1 || hFnDocs[0]["s"] == "" || hFnDocs[0]["v"] == "" {
			t.Fatalf("FT.HYBRID FUNCTION WITHCURSOR = cursor=%d total=%d docs=%v err=%v", hCursor, hFnTotal, hFnDocs, err)
		}
		if hCursor <= 0 {
			t.Fatalf("FT.HYBRID FUNCTION WITHCURSOR expected cursor > 0 for 2 matching docs with COUNT 1, got %d", hCursor)
		}
		t.Cleanup(func() {
			cctx, ccancel := cleanupCtx()
			defer ccancel()
			_ = client.Do(cctx, client.B().FtCursorDel().Index(idx).CursorId(hCursor).Build()).Error()
		})
		nextHCursor, _, nextHDocs, err := client.Do(ctx, client.B().FtCursorRead().Index(idx).CursorId(hCursor).Count(1).Build()).AsFtAggregateCursor()
		if err != nil || len(nextHDocs) != 1 || nextHCursor != 0 {
			t.Fatalf("FT.CURSOR READ (FT.HYBRID) = nextCursor=%d docs=%v err=%v; want 0, 1 doc", nextHCursor, nextHDocs, err)
		}
	})
}
