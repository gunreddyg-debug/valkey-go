package valkey

import (
	"context"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type dataServerVersion struct {
	valkey              bool
	cluster             bool
	major, minor, patch int
}

func parseDataVersionTuple(raw string) (int, int, int, error) {
	if idx := strings.IndexAny(raw, "-+"); idx >= 0 {
		raw = raw[:idx]
	}
	parts := strings.Split(strings.TrimSpace(raw), ".")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, 0, 0, fmt.Errorf("invalid version %q", raw)
	}
	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid major in %q: %w", raw, err)
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid minor in %q: %w", raw, err)
	}
	patch := 0
	if len(parts) == 3 {
		patch, err = strconv.Atoi(parts[2])
		if err != nil {
			return 0, 0, 0, fmt.Errorf("invalid patch in %q: %w", raw, err)
		}
	}
	return major, minor, patch, nil
}

func (v dataServerVersion) atLeast(t *testing.T, minVer string) bool {
	t.Helper()
	major, minor, patch, err := parseDataVersionTuple(minVer)
	if err != nil {
		t.Fatalf("invalid minimum version %q: %v", minVer, err)
	}
	if v.major != major {
		return v.major > major
	}
	if v.minor != minor {
		return v.minor > minor
	}
	return v.patch >= patch
}

func (v dataServerVersion) String() string {
	return fmt.Sprintf("%d.%d.%d", v.major, v.minor, v.patch)
}

func detectDataServerVersion(t *testing.T, client Client) dataServerVersion {
	t.Helper()
	info, err := client.Do(context.Background(), client.B().Info().Section("server").Build()).ToString()
	if err != nil {
		t.Fatalf("INFO server: %v", err)
	}
	var isValkey, isCluster bool
	var valkeyVer, redisVer string
	for _, line := range strings.Split(info, "\n") {
		line = strings.TrimSpace(line)
		if v, ok := strings.CutPrefix(line, "server_name:"); ok && strings.EqualFold(strings.TrimSpace(v), "valkey") {
			isValkey = true
		} else if v, ok := strings.CutPrefix(line, "valkey_version:"); ok {
			isValkey = true
			valkeyVer = strings.TrimSpace(v)
		} else if v, ok := strings.CutPrefix(line, "redis_version:"); ok {
			redisVer = strings.TrimSpace(v)
		} else if v, ok := strings.CutPrefix(line, "redis_mode:"); ok && strings.EqualFold(strings.TrimSpace(v), "cluster") {
			isCluster = true
		} else if v, ok := strings.CutPrefix(line, "server_mode:"); ok && strings.EqualFold(strings.TrimSpace(v), "cluster") {
			isCluster = true
		}
	}
	if !isValkey {
		return dataServerVersion{cluster: isCluster}
	}
	raw := valkeyVer
	if raw == "" {
		raw = redisVer
	}
	major, minor, patch, err := parseDataVersionTuple(raw)
	if err != nil {
		t.Fatalf("parse server version %q: %v", raw, err)
	}
	return dataServerVersion{valkey: true, cluster: isCluster, major: major, minor: minor, patch: patch}
}

func requireDataValkeyVersion(t *testing.T, v dataServerVersion, minVer string) {
	t.Helper()
	if !v.valkey {
		t.Skip("server is not Valkey")
	}
	if !v.atLeast(t, minVer) {
		t.Skipf("requires Valkey >= %s, server is %s", minVer, v)
	}
}

func dataTestKey(t *testing.T, prefix string) string {
	t.Helper()
	return prefix + ":" + strings.ReplaceAll(t.Name(), "/", ":") + ":" + strconv.FormatInt(time.Now().UnixNano(), 36)
}

func deleteDataKeys(ctx context.Context, c Client, keys ...string) {
	for _, k := range keys {
		_ = c.Do(ctx, c.B().Del().Key(k).Build()).Error()
	}
}

func TestValkeyOptionsAndRoutingIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	defer ShouldNotLeak(SetupLeakDetection())

	addr := os.Getenv("VALKEY_ADDR")
	if addr == "" {
		addr = "127.0.0.1:6379"
	}

	client, err := NewClient(ClientOption{
		InitAddress:       []string{addr},
		ConnWriteTimeout:  180 * time.Second,
		PipelineMultiplex: 1,
		BlockingPoolSize:  10,
	})
	if err != nil {
		t.Fatalf("connect %s: %v", addr, err)
	}
	defer client.Close()

	ctx := context.Background()
	v := detectDataServerVersion(t, client)
	t.Logf("server: valkey=%v cluster=%v version=%s", v.valkey, v.cluster, v)

	t.Run("9.0 hash TTL read-only and client-side caching", func(t *testing.T) {
		requireDataValkeyVersion(t, v, "9.0.0")
		k := dataTestKey(t, "httl")
		t.Cleanup(func() {
			deleteDataKeys(ctx, client, k)
		})

		writer, err := NewClient(ClientOption{
			InitAddress:       []string{addr},
			DisableCache:      true,
			PipelineMultiplex: 1,
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(writer.Close)

		if err := writer.Do(ctx, writer.B().Hset().Key(k).FieldValue().FieldValue("f", "v").Build()).Error(); err != nil {
			t.Fatal(err)
		}
		if err := writer.Do(ctx, writer.B().Hexpire().Key(k).Seconds(120).Fields().Numfields(1).Field("f").Build()).Error(); err != nil {
			t.Fatal(err)
		}

		for _, cmd := range []Completed{
			client.B().Httl().Key(k).Fields().Numfields(1).Field("f").Build(),
			client.B().Hpttl().Key(k).Fields().Numfields(1).Field("f").Build(),
			client.B().Hexpiretime().Key(k).Fields().Numfields(1).Field("f").Build(),
			client.B().Hpexpiretime().Key(k).Fields().Numfields(1).Field("f").Build(),
		} {
			if !cmd.IsReadOnly() || !cmd.IsRetryable() || cmd.IsWrite() {
				t.Fatalf("%v flags unexpected: readonly=%v retryable=%v write=%v", cmd.Commands(), cmd.IsReadOnly(), cmd.IsRetryable(), cmd.IsWrite())
			}
		}

		// Verify all four cache hits and returned cached values.
		for _, tc := range []struct {
			name  string
			build func() Cacheable
		}{
			{"HTTL", func() Cacheable { return client.B().Httl().Key(k).Fields().Numfields(1).Field("f").Cache() }},
			{"HPTTL", func() Cacheable { return client.B().Hpttl().Key(k).Fields().Numfields(1).Field("f").Cache() }},
			{"HEXPIRETIME", func() Cacheable { return client.B().Hexpiretime().Key(k).Fields().Numfields(1).Field("f").Cache() }},
			{"HPEXPIRETIME", func() Cacheable { return client.B().Hpexpiretime().Key(k).Fields().Numfields(1).Field("f").Cache() }},
		} {
			first, err := client.DoCache(ctx, tc.build(), time.Minute).AsIntSlice()
			if err != nil || len(first) != 1 || first[0] <= 0 {
				t.Fatalf("%s initial DoCache = %v, %v", tc.name, first, err)
			}
			r := client.DoCache(ctx, tc.build(), time.Minute)
			second, err := r.AsIntSlice()
			if !r.IsCacheHit() || err != nil || !slices.Equal(second, first) {
				t.Fatalf("%s second DoCache = (hit=%v val=%v err=%v), want (true, %v, nil)", tc.name, r.IsCacheHit(), second, err, first)
			}
		}

		// Mutate expiry from a separate writer client; HEXPIRETIME cache must invalidate.
		exp := func() Cacheable {
			return client.B().Hexpiretime().Key(k).Fields().Numfields(1).Field("f").Cache()
		}
		before, err := client.DoCache(ctx, exp(), time.Minute).AsIntSlice()
		if err != nil || len(before) != 1 {
			t.Fatalf("HEXPIRETIME before = %v, %v", before, err)
		}
		if err := writer.Do(ctx, writer.B().Hexpire().Key(k).Seconds(5000).Fields().Numfields(1).Field("f").Build()).Error(); err != nil {
			t.Fatal(err)
		}
		var after []int64
		var pollErr error
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			if after, pollErr = client.DoCache(ctx, exp(), time.Minute).AsIntSlice(); pollErr == nil && len(after) == 1 && after[0] != before[0] {
				break
			}
		}
		if len(after) != 1 || after[0] == before[0] {
			t.Fatalf("cached HEXPIRETIME was not invalidated after HEXPIRE: before=%v after=%v err=%v", before, after, pollErr)
		}

		// Re-populate HTTL and assert a cache hit before HPERSIST so we genuinely test HPERSIST invalidation.
		httl := func() Cacheable {
			return client.B().Httl().Key(k).Fields().Numfields(1).Field("f").Cache()
		}
		beforeTTL, err := client.DoCache(ctx, httl(), time.Minute).AsIntSlice()
		if err != nil || len(beforeTTL) != 1 || beforeTTL[0] <= 0 {
			t.Fatalf("HTTL before HPERSIST = %v, %v", beforeTTL, err)
		}
		if r := client.DoCache(ctx, httl(), time.Minute); !r.IsCacheHit() {
			t.Fatalf("HTTL before HPERSIST was not a cache hit (err=%v)", r.Error())
		}
		if err := writer.Do(ctx, writer.B().Hpersist().Key(k).Fields().Numfields(1).Field("f").Build()).Error(); err != nil {
			t.Fatal(err)
		}
		var persisted []int64
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			if persisted, pollErr = client.DoCache(ctx, httl(), time.Minute).AsIntSlice(); pollErr == nil && len(persisted) == 1 && persisted[0] == -1 {
				break
			}
		}
		if len(persisted) != 1 || persisted[0] != -1 {
			t.Fatalf("cached HTTL was not invalidated after HPERSIST: got %v (err=%v), want [-1]", persisted, pollErr)
		}
	})

	t.Run("9.0 GEOSEARCH and GEOSEARCHSTORE BYPOLYGON", func(t *testing.T) {
		requireDataValkeyVersion(t, v, "9.0.0")
		tag := dataTestKey(t, "geo")
		src := "{" + tag + "}:src"
		dst := "{" + tag + "}:dst"
		t.Cleanup(func() {
			deleteDataKeys(ctx, client, src, dst)
		})

		if err := client.Do(ctx, client.B().Geoadd().Key(src).LongitudeLatitudeMember().
			LongitudeLatitudeMember(5, 5, "inside").
			LongitudeLatitudeMember(20, 20, "outside").Build()).Error(); err != nil {
			t.Fatal(err)
		}

		got, err := client.Do(ctx, client.B().Geosearch().Key(src).NumVertices(4).
			Longitude(0).Latitude(0).
			Longitude(10).Latitude(0).
			Longitude(10).Latitude(10).
			Longitude(0).Latitude(10).Build()).AsStrSlice()
		if err != nil || len(got) != 1 || got[0] != "inside" {
			t.Fatalf("GEOSEARCH BYPOLYGON = %v, %v; want [inside]", got, err)
		}

		n, err := client.Do(ctx, client.B().Geosearchstore().Destination(dst).Source(src).NumVertices(4).
			Longitude(0).Latitude(0).
			Longitude(10).Latitude(0).
			Longitude(10).Latitude(10).
			Longitude(0).Latitude(10).Build()).AsInt64()
		if err != nil || n != 1 {
			t.Fatalf("GEOSEARCHSTORE BYPOLYGON = %d, %v; want 1", n, err)
		}
		stored, err := client.Do(ctx, client.B().Zrange().Key(dst).Min("0").Max("-1").Build()).AsStrSlice()
		if err != nil || len(stored) != 1 || stored[0] != "inside" {
			t.Fatalf("GEOSEARCHSTORE destination = %v, %v; want [inside]", stored, err)
		}
	})

	t.Run("9.1 HSETEX NX and XX", func(t *testing.T) {
		requireDataValkeyVersion(t, v, "9.1.0")
		k := dataTestKey(t, "hsetex")
		missing := k + ":missing"
		wrong := k + ":str"
		t.Cleanup(func() {
			deleteDataKeys(ctx, client, k, missing, wrong)
		})

		mustInt := func(cmd Completed) int64 {
			t.Helper()
			n, err := client.Do(ctx, cmd).AsInt64()
			if err != nil {
				t.Fatalf("%v: %v", cmd.Commands(), err)
			}
			return n
		}

		// NX + FXX on missing key is valid syntax and must return 0 without creating the key.
		if n := mustInt(client.B().Hsetex().Key(missing).Nx().Fxx().Fields().Numfields(1).FieldValue().FieldValue("f", "v").Build()); n != 0 {
			t.Fatalf("HSETEX NX FXX on missing key = %d, want 0", n)
		}
		if exists := mustInt(client.B().Exists().Key(missing).Build()); exists != 0 {
			t.Fatalf("HSETEX NX FXX must not create key")
		}

		// NX creates missing key, rejects existing key.
		if n := mustInt(client.B().Hsetex().Key(k).Nx().Fnx().Ex(120).Fields().Numfields(1).FieldValue().FieldValue("f", "v1").Build()); n != 1 {
			t.Fatalf("HSETEX NX FNX EX on missing key = %d, want 1", n)
		}
		if n := mustInt(client.B().Hsetex().Key(k).Nx().Fields().Numfields(1).FieldValue().FieldValue("g", "v2").Build()); n != 0 {
			t.Fatalf("HSETEX NX on existing key = %d, want 0", n)
		}

		// XX rejects missing key, updates existing key with FNX and FXX.
		if n := mustInt(client.B().Hsetex().Key(missing).Xx().Fields().Numfields(1).FieldValue().FieldValue("f", "v").Build()); n != 0 {
			t.Fatalf("HSETEX XX on missing key = %d, want 0", n)
		}
		if n := mustInt(client.B().Hsetex().Key(k).Xx().Fnx().Ex(120).Fields().Numfields(1).FieldValue().FieldValue("g", "v2").Build()); n != 1 {
			t.Fatalf("HSETEX XX FNX on existing key = %d, want 1", n)
		}
		if n := mustInt(client.B().Hsetex().Key(k).Xx().Fxx().Keepttl().Fields().Numfields(1).FieldValue().FieldValue("f", "v1-updated").Build()); n != 1 {
			t.Fatalf("HSETEX XX FXX KEEPTTL on existing field = %d, want 1", n)
		}

		// Non-hash key returns WRONGTYPE even with NX or XX.
		if err := client.Do(ctx, client.B().Set().Key(wrong).Value("plain").Build()).Error(); err != nil {
			t.Fatal(err)
		}
		for _, cmd := range []Completed{
			client.B().Hsetex().Key(wrong).Nx().Fields().Numfields(1).FieldValue().FieldValue("f", "v").Build(),
			client.B().Hsetex().Key(wrong).Xx().Fields().Numfields(1).FieldValue().FieldValue("f", "v").Build(),
		} {
			if err := client.Do(ctx, cmd).Error(); err == nil || !strings.Contains(err.Error(), "WRONGTYPE") {
				t.Fatalf("%v on string key: want WRONGTYPE, got %v", cmd.Commands(), err)
			}
		}
	})

	t.Run("9.2 INCREX NX and XX (RESP3 and RESP2)", func(t *testing.T) {
		requireDataValkeyVersion(t, v, "9.2.0")
		for _, resp2 := range []bool{false, true} {
			protoName := "RESP3"
			if resp2 {
				protoName = "RESP2"
			}
			t.Run(protoName, func(t *testing.T) {
				c, err := NewClient(ClientOption{
					InitAddress:       []string{addr},
					AlwaysRESP2:       resp2,
					DisableCache:      true,
					PipelineMultiplex: 1,
				})
				if err != nil {
					t.Fatal(err)
				}
				// Register Close before DEL so LIFO cleanup deletes keys while c is still open.
				t.Cleanup(c.Close)

				k := dataTestKey(t, "increx")
				kf := k + ":float"
				kMissing := k + ":missing"
				kStr := k + ":nonnum"
				t.Cleanup(func() {
					deleteDataKeys(ctx, c, k, kf, kMissing, kStr)
				})

				// XX on missing key returns [0, 0] (never nil) and does not create key.
				got, err := c.Do(ctx, c.B().Increx().Key(kMissing).Xx().Byint(3).Build()).AsIntSlice()
				if err != nil || len(got) != 2 || got[0] != 0 || got[1] != 0 {
					t.Fatalf("INCREX XX missing = %v, %v; want [0 0]", got, err)
				}
				if exists, err := c.Do(ctx, c.B().Exists().Key(kMissing).Build()).AsInt64(); err != nil || exists != 0 {
					t.Fatalf("INCREX XX missing must not create key: exists=%d err=%v", exists, err)
				}

				// NX on missing key creates key and sets TTL.
				got, err = c.Do(ctx, c.B().Increx().Key(k).Nx().Byint(5).ExSeconds(120).Enx().Build()).AsIntSlice()
				if err != nil || len(got) != 2 || got[0] != 5 || got[1] != 5 {
					t.Fatalf("INCREX NX missing = %v, %v; want [5 5]", got, err)
				}

				// NX on existing key returns [5, 0] (never nil) and does not overwrite TTL.
				got, err = c.Do(ctx, c.B().Increx().Key(k).Nx().Byint(5).ExSeconds(5000).Build()).AsIntSlice()
				if err != nil || len(got) != 2 || got[0] != 5 || got[1] != 0 {
					t.Fatalf("INCREX NX existing = %v, %v; want [5 0]", got, err)
				}
				if ttl, err := c.Do(ctx, c.B().Ttl().Key(k).Build()).AsInt64(); err != nil || ttl <= 0 || ttl > 120 {
					t.Fatalf("declined INCREX NX should keep original TTL <= 120, got %d, %v", ttl, err)
				}

				// XX on existing key with bounds & saturate increments.
				got, err = c.Do(ctx, c.B().Increx().Key(k).Xx().Byint(20).Ubound(10).Saturate().Build()).AsIntSlice()
				if err != nil || len(got) != 2 || got[0] != 10 || got[1] != 5 {
					t.Fatalf("INCREX XX saturate = %v, %v; want [10 5]", got, err)
				}

				// Float mode: XX missing -> [0, 0], NX missing -> [1.5, 1.5], NX existing -> [1.5, 0].
				fgot, err := c.Do(ctx, c.B().Increx().Key(kf).Xx().Byfloat(1.5).Build()).AsFloatSlice()
				if err != nil || len(fgot) != 2 || fgot[0] != 0 || fgot[1] != 0 {
					t.Fatalf("INCREX XX BYFLOAT missing = %v, %v; want [0 0]", fgot, err)
				}
				fgot, err = c.Do(ctx, c.B().Increx().Key(kf).Nx().Byfloat(1.5).Build()).AsFloatSlice()
				if err != nil || len(fgot) != 2 || math.IsNaN(fgot[0]) || math.IsNaN(fgot[1]) || !(math.Abs(fgot[0]-1.5) <= 1e-9) || !(math.Abs(fgot[1]-1.5) <= 1e-9) {
					t.Fatalf("INCREX NX BYFLOAT missing = %v, %v; want [1.5 1.5]", fgot, err)
				}
				fgot, err = c.Do(ctx, c.B().Increx().Key(kf).Nx().Byfloat(2.0).Build()).AsFloatSlice()
				if err != nil || len(fgot) != 2 || math.IsNaN(fgot[0]) || math.IsNaN(fgot[1]) || !(math.Abs(fgot[0]-1.5) <= 1e-9) || fgot[1] != 0 {
					t.Fatalf("INCREX NX BYFLOAT existing = %v, %v; want [1.5 0]", fgot, err)
				}

				// Existing non-numeric string returns an error even when NX is set.
				if err := c.Do(ctx, c.B().Set().Key(kStr).Value("not-a-number").Build()).Error(); err != nil {
					t.Fatal(err)
				}
				if err := c.Do(ctx, c.B().Increx().Key(kStr).Nx().Byint(1).Build()).Error(); err == nil {
					t.Fatalf("INCREX NX on non-numeric string expected error, got nil")
				}
			})
		}
	})

	t.Run("9.2 MOVE REPLACE", func(t *testing.T) {
		requireDataValkeyVersion(t, v, "9.2.0")
		if v.cluster {
			t.Skip("MOVE REPLACE test requires standalone multi-DB mode")
		}
		k := dataTestKey(t, "move")
		kMissing := k + ":missing"
		kNoTTL := k + ":nottl"

		db1, err := NewClient(ClientOption{
			InitAddress:       []string{addr},
			SelectDB:          1,
			DisableCache:      true,
			PipelineMultiplex: 1,
		})
		if err != nil {
			t.Fatal(err)
		}
		// Register Close before DEL so LIFO cleanup deletes DB 1 keys while db1 is still open.
		t.Cleanup(db1.Close)
		t.Cleanup(func() {
			deleteDataKeys(ctx, client, k, kMissing, kNoTTL)
			deleteDataKeys(ctx, db1, k, kMissing, kNoTTL)
		})

		// Missing source with REPLACE returns 0 and leaves db1 untouched.
		if err := db1.Do(ctx, db1.B().Set().Key(kMissing).Value("keep").Build()).Error(); err != nil {
			t.Fatal(err)
		}
		if n, err := client.Do(ctx, client.B().Move().Key(kMissing).Db(1).Replace().Build()).AsInt64(); err != nil || n != 0 {
			t.Fatalf("MOVE REPLACE missing source = %d, %v; want 0", n, err)
		}
		if got, err := db1.Do(ctx, db1.B().Get().Key(kMissing).Build()).ToString(); err != nil || got != "keep" {
			t.Fatalf("db1 value after missing-source MOVE REPLACE = %q, %v; want keep", got, err)
		}

		// Replace an existing hash in db1 with a string with TTL from db0.
		if err := client.Do(ctx, client.B().Set().Key(k).Value("from-db0").ExSeconds(120).Build()).Error(); err != nil {
			t.Fatal(err)
		}
		if err := db1.Do(ctx, db1.B().Hset().Key(k).FieldValue().FieldValue("f", "old-hash").Build()).Error(); err != nil {
			t.Fatal(err)
		}
		if n, err := client.Do(ctx, client.B().Move().Key(k).Db(1).Build()).AsInt64(); err != nil || n != 0 {
			t.Fatalf("MOVE without REPLACE onto existing key = %d, %v; want 0", n, err)
		}
		if n, err := client.Do(ctx, client.B().Move().Key(k).Db(1).Replace().Build()).AsInt64(); err != nil || n != 1 {
			t.Fatalf("MOVE REPLACE = %d, %v; want 1", n, err)
		}
		if got, err := db1.Do(ctx, db1.B().Get().Key(k).Build()).ToString(); err != nil || got != "from-db0" {
			t.Fatalf("db1 value after MOVE REPLACE = %q, %v; want from-db0", got, err)
		}
		if ttl, err := db1.Do(ctx, db1.B().Ttl().Key(k).Build()).AsInt64(); err != nil || ttl <= 0 || ttl > 120 {
			t.Fatalf("db1 TTL after MOVE REPLACE = %d, %v; want (0, 120]", ttl, err)
		}

		// Source without TTL replaces destination with TTL and clears destination TTL (-1).
		if err := client.Do(ctx, client.B().Set().Key(kNoTTL).Value("persistent").Build()).Error(); err != nil {
			t.Fatal(err)
		}
		if err := db1.Do(ctx, db1.B().Set().Key(kNoTTL).Value("ephemeral").ExSeconds(300).Build()).Error(); err != nil {
			t.Fatal(err)
		}
		if n, err := client.Do(ctx, client.B().Move().Key(kNoTTL).Db(1).Replace().Build()).AsInt64(); err != nil || n != 1 {
			t.Fatalf("MOVE REPLACE clearing TTL = %d, %v; want 1", n, err)
		}
		if ttl, err := db1.Do(ctx, db1.B().Ttl().Key(kNoTTL).Build()).AsInt64(); err != nil || ttl != -1 {
			t.Fatalf("db1 TTL after moving persistent key = %d, %v; want -1", ttl, err)
		}

		// Same-DB MOVE REPLACE returns sameobjecterr.
		if err := client.Do(ctx, client.B().Move().Key(k).Db(0).Replace().Build()).Error(); err == nil || !strings.Contains(err.Error(), "same") {
			t.Fatalf("same-DB MOVE REPLACE: want same-object error, got %v", err)
		}
	})

	t.Run("9.2 SISMEMBER XX and client-side caching", func(t *testing.T) {
		requireDataValkeyVersion(t, v, "9.2.0")
		k := dataTestKey(t, "sismember")
		wrong := k + ":str"
		t.Cleanup(func() {
			deleteDataKeys(ctx, client, k, wrong)
		})

		// Missing key returns -1 with XX vs 0 without XX, and caches independently.
		if n, err := client.DoCache(ctx, client.B().Sismember().Key(k).Member("a").Cache(), time.Minute).AsInt64(); err != nil || n != 0 {
			t.Fatalf("SISMEMBER missing = %d, %v; want 0", n, err)
		}
		if n, err := client.DoCache(ctx, client.B().Sismember().Key(k).Member("a").Xx().Cache(), time.Minute).AsInt64(); err != nil || n != -1 {
			t.Fatalf("SISMEMBER XX missing = %d, %v; want -1", n, err)
		}
		r := client.DoCache(ctx, client.B().Sismember().Key(k).Member("a").Xx().Cache(), time.Minute)
		if cn, cerr := r.AsInt64(); !r.IsCacheHit() || cerr != nil || cn != -1 {
			t.Fatalf("second SISMEMBER XX on missing key = (hit=%v val=%d err=%v), want (true, -1, nil)", r.IsCacheHit(), cn, cerr)
		}

		// Adding member invalidates cached -1 -> 1; non-member returns 0.
		if err := client.Do(ctx, client.B().Sadd().Key(k).Member("a").Build()).Error(); err != nil {
			t.Fatal(err)
		}
		var after int64
		var pollErr error
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			if after, pollErr = client.DoCache(ctx, client.B().Sismember().Key(k).Member("a").Xx().Cache(), time.Minute).AsInt64(); pollErr == nil && after == 1 {
				break
			}
		}
		if after != 1 {
			t.Fatalf("cached SISMEMBER XX was not invalidated after SADD: got %d (err=%v), want 1", after, pollErr)
		}
		if n, err := client.Do(ctx, client.B().Sismember().Key(k).Member("b").Xx().Build()).AsInt64(); err != nil || n != 0 {
			t.Fatalf("SISMEMBER XX non-member = %d, %v; want 0", n, err)
		}

		// Non-set key returns WRONGTYPE.
		if err := client.Do(ctx, client.B().Set().Key(wrong).Value("v").Build()).Error(); err != nil {
			t.Fatal(err)
		}
		if err := client.Do(ctx, client.B().Sismember().Key(wrong).Member("a").Xx().Build()).Error(); err == nil || !strings.Contains(err.Error(), "WRONGTYPE") {
			t.Fatalf("SISMEMBER XX on string key: want WRONGTYPE, got %v", err)
		}
	})

	t.Run("9.2 ZRANGE family XX (RESP3, RESP2, and caching)", func(t *testing.T) {
		requireDataValkeyVersion(t, v, "9.2.0")

		for _, resp2 := range []bool{false, true} {
			protoName := "RESP3"
			if resp2 {
				protoName = "RESP2"
			}
			t.Run(protoName, func(t *testing.T) {
				c, err := NewClient(ClientOption{
					InitAddress:       []string{addr},
					AlwaysRESP2:       resp2,
					DisableCache:      true,
					PipelineMultiplex: 1,
				})
				if err != nil {
					t.Fatal(err)
				}
				// Register Close before DEL so LIFO cleanup deletes keys while c is still open.
				t.Cleanup(c.Close)

				k := dataTestKey(t, "zrange")
				wrong := k + ":str"
				t.Cleanup(func() {
					deleteDataKeys(ctx, c, k, wrong)
				})

				allSix := func(key string) []Completed {
					return []Completed{
						c.B().Zrange().Key(key).Min("0").Max("-1").Xx().Build(),
						c.B().Zrangebylex().Key(key).Min("-").Max("+").Xx().Build(),
						c.B().Zrangebyscore().Key(key).Min("-inf").Max("+inf").Xx().Build(),
						c.B().Zrevrange().Key(key).Start(0).Stop(-1).Xx().Build(),
						c.B().Zrevrangebylex().Key(key).Max("+").Min("-").Xx().Build(),
						c.B().Zrevrangebyscore().Key(key).Max("+inf").Min("-inf").Xx().Build(),
					}
				}

				// Missing key: all 6 return Nil on both RESP2 and RESP3.
				for _, cmd := range allSix(k) {
					if _, err := c.Do(ctx, cmd).AsStrSlice(); !IsValkeyNil(err) {
						t.Fatalf("%v on missing key: want Nil, got %v", cmd.Commands(), err)
					}
				}

				// Non-zset key: WRONGTYPE.
				if err := c.Do(ctx, c.B().Set().Key(wrong).Value("v").Build()).Error(); err != nil {
					t.Fatal(err)
				}
				if err := c.Do(ctx, c.B().Zrange().Key(wrong).Min("0").Max("-1").Xx().Build()).Error(); err == nil || !strings.Contains(err.Error(), "WRONGTYPE") {
					t.Fatalf("ZRANGE XX on string key: want WRONGTYPE, got %v", err)
				}

				// Populate zset: empty-range queries return empty slice (NOT Nil); matching queries return data.
				if err := c.Do(ctx, c.B().Zadd().Key(k).ScoreMember().ScoreMember(1, "a").ScoreMember(1, "b").Build()).Error(); err != nil {
					t.Fatal(err)
				}
				for _, cmd := range []Completed{
					c.B().Zrange().Key(k).Min("5").Max("10").Xx().Build(),
					c.B().Zrangebylex().Key(k).Min("[z").Max("+").Xx().Build(),
					c.B().Zrangebyscore().Key(k).Min("10").Max("20").Xx().Build(),
					c.B().Zrevrange().Key(k).Start(5).Stop(10).Xx().Build(),
					c.B().Zrevrangebylex().Key(k).Max("+").Min("[z").Xx().Build(),
					c.B().Zrevrangebyscore().Key(k).Max("20").Min("10").Xx().Build(),
				} {
					got, err := c.Do(ctx, cmd).AsStrSlice()
					if err != nil || len(got) != 0 {
						t.Fatalf("%v on existing key empty range = %v, %v; want [], nil", cmd.Commands(), got, err)
					}
				}

				for _, cmd := range allSix(k) {
					got, err := c.Do(ctx, cmd).AsStrSlice()
					if err != nil || len(got) != 2 {
						t.Fatalf("%v on existing key = %v, %v; want 2 elements", cmd.Commands(), got, err)
					}
				}

				// Verify WITHSCORES + XX + LIMIT combinations.
				zscores, err := c.Do(ctx, c.B().Zrevrangebyscore().Key(k).Max("+inf").Min("-inf").Withscores().Limit(0, 1).Xx().Build()).AsZScores()
				if err != nil || len(zscores) != 1 || zscores[0].Member != "b" || zscores[0].Score != 1 {
					t.Fatalf("ZREVRANGEBYSCORE WITHSCORES LIMIT XX = %v, %v", zscores, err)
				}
			})
		}

		// Client-side caching for ZRANGE XX: caches Nil on missing key, does not collide with non-XX, invalidates on ZADD.
		k := dataTestKey(t, "zcache")
		t.Cleanup(func() {
			deleteDataKeys(ctx, client, k)
		})
		if got, err := client.DoCache(ctx, client.B().Zrange().Key(k).Min("0").Max("-1").Cache(), time.Minute).AsStrSlice(); err != nil || len(got) != 0 {
			t.Fatalf("ZRANGE missing DoCache = %v, %v; want []", got, err)
		}
		if _, err := client.DoCache(ctx, client.B().Zrange().Key(k).Min("0").Max("-1").Xx().Cache(), time.Minute).AsStrSlice(); !IsValkeyNil(err) {
			t.Fatalf("ZRANGE XX missing DoCache: want Nil, got %v", err)
		}
		r := client.DoCache(ctx, client.B().Zrange().Key(k).Min("0").Max("-1").Xx().Cache(), time.Minute)
		if !r.IsCacheHit() || !IsValkeyNil(r.Error()) {
			t.Fatalf("second ZRANGE XX on missing key = (hit=%v err=%v), want (true, Nil)", r.IsCacheHit(), r.Error())
		}
		if err := client.Do(ctx, client.B().Zadd().Key(k).ScoreMember().ScoreMember(1, "x").Build()).Error(); err != nil {
			t.Fatal(err)
		}
		var after []string
		var pollErr error
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			if after, pollErr = client.DoCache(ctx, client.B().Zrange().Key(k).Min("0").Max("-1").Xx().Cache(), time.Minute).AsStrSlice(); pollErr == nil && len(after) == 1 && after[0] == "x" {
				break
			}
		}
		if len(after) != 1 || after[0] != "x" {
			t.Fatalf("cached ZRANGE XX was not invalidated after ZADD: got %v (err=%v), want [x]", after, pollErr)
		}
	})
}
