package cmds

import (
	"reflect"
	"testing"
)

func TestValkey9OptionsAndHashTTLRouting(t *testing.T) {
	b := NewBuilder(InitSlot)

	t.Run("9.0 hash TTL commands are read-only, retryable, and cacheable", func(t *testing.T) {
		cases := []struct {
			name string
			cmd  Completed
			cc   Cacheable
			want []string
		}{
			{
				"HTTL",
				b.Httl().Key("h:k").Fields().Numfields(1).Field("f1").Build(),
				b.Httl().Key("h:k").Fields().Numfields(1).Field("f1").Cache(),
				[]string{"HTTL", "h:k", "FIELDS", "1", "f1"},
			},
			{
				"HPTTL",
				b.Hpttl().Key("h:k").Fields().Numfields(1).Field("f1").Build(),
				b.Hpttl().Key("h:k").Fields().Numfields(1).Field("f1").Cache(),
				[]string{"HPTTL", "h:k", "FIELDS", "1", "f1"},
			},
			{
				"HEXPIRETIME",
				b.Hexpiretime().Key("h:k").Fields().Numfields(1).Field("f1").Build(),
				b.Hexpiretime().Key("h:k").Fields().Numfields(1).Field("f1").Cache(),
				[]string{"HEXPIRETIME", "h:k", "FIELDS", "1", "f1"},
			},
			{
				"HPEXPIRETIME",
				b.Hpexpiretime().Key("h:k").Fields().Numfields(1).Field("f1").Build(),
				b.Hpexpiretime().Key("h:k").Fields().Numfields(1).Field("f1").Cache(),
				[]string{"HPEXPIRETIME", "h:k", "FIELDS", "1", "f1"},
			},
		}
		seen := make(map[string]struct{}, len(cases))
		for _, tc := range cases {
			if !reflect.DeepEqual(tc.cmd.Commands(), tc.want) {
				t.Fatalf("%s: got %v, want %v", tc.name, tc.cmd.Commands(), tc.want)
			}
			if !tc.cmd.IsReadOnly() || !tc.cmd.IsRetryable() || tc.cmd.IsWrite() {
				t.Fatalf("%s flags: readonly=%v retryable=%v write=%v", tc.name, tc.cmd.IsReadOnly(), tc.cmd.IsRetryable(), tc.cmd.IsWrite())
			}
			k, ck := CacheKey(tc.cc)
			if k != "h:k" || ck == "" {
				t.Fatalf("%s CacheKey: key=%q cmd=%q", tc.name, k, ck)
			}
			if _, dup := seen[ck]; dup {
				t.Fatalf("%s duplicate CacheKey %q", tc.name, ck)
			}
			seen[ck] = struct{}{}
		}
	})

	t.Run("9.0 GEOSEARCH and GEOSEARCHSTORE BYPOLYGON without FROMMEMBER/FROMLONLAT", func(t *testing.T) {
		gs := b.Geosearch().Key("geo:k").NumVertices(3).
			Longitude(0).Latitude(0).
			Longitude(10).Latitude(0).
			Longitude(5).Latitude(10).Count(10).Withcoord().Build()
		wantGS := []string{"GEOSEARCH", "geo:k", "BYPOLYGON", "3", "0", "0", "10", "0", "5", "10", "COUNT", "10", "WITHCOORD"}
		if !reflect.DeepEqual(gs.Commands(), wantGS) {
			t.Fatalf("GEOSEARCH BYPOLYGON: got %v, want %v", gs.Commands(), wantGS)
		}
		if !gs.IsReadOnly() || gs.IsWrite() {
			t.Fatalf("GEOSEARCH BYPOLYGON expected read-only")
		}
		gsCache := b.Geosearch().Key("geo:k").NumVertices(3).
			Longitude(0).Latitude(0).
			Longitude(10).Latitude(0).
			Longitude(5).Latitude(10).Cache()
		if k, ck := CacheKey(gsCache); k != "geo:k" || ck == "" {
			t.Fatalf("GEOSEARCH BYPOLYGON CacheKey = (%q, %q)", k, ck)
		}

		gss := b.Geosearchstore().Destination("{geo}:dst").Source("{geo}:src").NumVertices(3).
			Longitude(0).Latitude(0).
			Longitude(10).Latitude(0).
			Longitude(5).Latitude(10).Storedist().Build()
		wantGSS := []string{"GEOSEARCHSTORE", "{geo}:dst", "{geo}:src", "BYPOLYGON", "3", "0", "0", "10", "0", "5", "10", "STOREDIST"}
		if !reflect.DeepEqual(gss.Commands(), wantGSS) {
			t.Fatalf("GEOSEARCHSTORE BYPOLYGON: got %v, want %v", gss.Commands(), wantGSS)
		}
		if !gss.IsWrite() || gss.IsReadOnly() {
			t.Fatalf("GEOSEARCHSTORE BYPOLYGON expected write command")
		}
	})

	t.Run("9.1 HSETEX NX/XX combinations", func(t *testing.T) {
		cases := []struct {
			cmd  Completed
			want []string
		}{
			{
				b.Hsetex().Key("k").Nx().Fields().Numfields(1).FieldValue().FieldValue("f", "v").Build(),
				[]string{"HSETEX", "k", "NX", "FIELDS", "1", "f", "v"},
			},
			{
				b.Hsetex().Key("k").Xx().Fnx().Ex(60).Fields().Numfields(1).FieldValue().FieldValue("f", "v").Build(),
				[]string{"HSETEX", "k", "XX", "FNX", "EX", "60", "FIELDS", "1", "f", "v"},
			},
			{
				b.Hsetex().Key("k").Nx().Fxx().Keepttl().Fields().Numfields(1).FieldValue().FieldValue("f", "v").Build(),
				[]string{"HSETEX", "k", "NX", "FXX", "KEEPTTL", "FIELDS", "1", "f", "v"},
			},
		}
		for _, tc := range cases {
			if !reflect.DeepEqual(tc.cmd.Commands(), tc.want) {
				t.Fatalf("HSETEX: got %v, want %v", tc.cmd.Commands(), tc.want)
			}
		}
	})

	t.Run("9.2 INCREX NX/XX", func(t *testing.T) {
		c1 := b.Increx().Key("k").Nx().Byint(5).Lbound(0).Ubound(10).Saturate().ExSeconds(60).Enx().Build()
		want1 := []string{"INCREX", "k", "NX", "BYINT", "5", "LBOUND", "0", "UBOUND", "10", "SATURATE", "EX", "60", "ENX"}
		if !reflect.DeepEqual(c1.Commands(), want1) {
			t.Fatalf("INCREX NX: got %v, want %v", c1.Commands(), want1)
		}
		c2 := b.Increx().Key("k").Xx().Byfloat(1.5).Persist().Build()
		want2 := []string{"INCREX", "k", "XX", "BYFLOAT", "1.5", "PERSIST"}
		if !reflect.DeepEqual(c2.Commands(), want2) {
			t.Fatalf("INCREX XX: got %v, want %v", c2.Commands(), want2)
		}
		c3 := b.Increx().Key("k").Xx().Build()
		if !reflect.DeepEqual(c3.Commands(), []string{"INCREX", "k", "XX"}) {
			t.Fatalf("INCREX XX minimal: got %v", c3.Commands())
		}
	})

	t.Run("9.2 MOVE REPLACE", func(t *testing.T) {
		c := b.Move().Key("k").Db(1).Replace().Build()
		if !reflect.DeepEqual(c.Commands(), []string{"MOVE", "k", "1", "REPLACE"}) {
			t.Fatalf("MOVE REPLACE: got %v", c.Commands())
		}
	})

	t.Run("9.2 SISMEMBER XX read-only and distinct CacheKey", func(t *testing.T) {
		base := b.Sismember().Key("s:k").Member("m").Cache()
		xx := b.Sismember().Key("s:k").Member("m").Xx().Cache()
		cmd := b.Sismember().Key("s:k").Member("m").Xx().Build()
		if !reflect.DeepEqual(cmd.Commands(), []string{"SISMEMBER", "s:k", "m", "XX"}) {
			t.Fatalf("SISMEMBER XX: got %v", cmd.Commands())
		}
		if !cmd.IsReadOnly() || cmd.IsWrite() {
			t.Fatalf("SISMEMBER XX expected read-only")
		}
		k1, ck1 := CacheKey(base)
		k2, ck2 := CacheKey(xx)
		if k1 != "s:k" || k2 != "s:k" || ck1 == ck2 {
			t.Fatalf("SISMEMBER XX cache key collision: (%q,%q) vs (%q,%q)", k1, ck1, k2, ck2)
		}
	})

	t.Run("9.2 ZRANGE family XX read-only and distinct CacheKey", func(t *testing.T) {
		cases := []struct {
			name string
			base Cacheable
			xx   Cacheable
			cmd  Completed
			want []string
		}{
			{
				"ZRANGE min/max",
				b.Zrange().Key("z:k").Min("0").Max("-1").Withscores().Cache(),
				b.Zrange().Key("z:k").Min("0").Max("-1").Withscores().Xx().Cache(),
				b.Zrange().Key("z:k").Min("0").Max("-1").Withscores().Xx().Build(),
				[]string{"ZRANGE", "z:k", "0", "-1", "WITHSCORES", "XX"},
			},
			{
				"ZRANGE start/stop",
				b.Zrange().Key("z:k").Start("0").Stop("10").Byscore().Rev().Limit(0, 5).Cache(),
				b.Zrange().Key("z:k").Start("0").Stop("10").Byscore().Rev().Limit(0, 5).Xx().Cache(),
				b.Zrange().Key("z:k").Start("0").Stop("10").Byscore().Rev().Limit(0, 5).Xx().Build(),
				[]string{"ZRANGE", "z:k", "0", "10", "BYSCORE", "REV", "LIMIT", "0", "5", "XX"},
			},
			{
				"ZRANGEBYLEX",
				b.Zrangebylex().Key("z:k").Min("-").Max("+").Limit(0, 5).Cache(),
				b.Zrangebylex().Key("z:k").Min("-").Max("+").Limit(0, 5).Xx().Cache(),
				b.Zrangebylex().Key("z:k").Min("-").Max("+").Limit(0, 5).Xx().Build(),
				[]string{"ZRANGEBYLEX", "z:k", "-", "+", "LIMIT", "0", "5", "XX"},
			},
			{
				"ZRANGEBYSCORE",
				b.Zrangebyscore().Key("z:k").Min("-inf").Max("+inf").Withscores().Limit(0, 5).Cache(),
				b.Zrangebyscore().Key("z:k").Min("-inf").Max("+inf").Withscores().Limit(0, 5).Xx().Cache(),
				b.Zrangebyscore().Key("z:k").Min("-inf").Max("+inf").Withscores().Limit(0, 5).Xx().Build(),
				[]string{"ZRANGEBYSCORE", "z:k", "-inf", "+inf", "WITHSCORES", "LIMIT", "0", "5", "XX"},
			},
			{
				"ZREVRANGE",
				b.Zrevrange().Key("z:k").Start(0).Stop(-1).Withscores().Cache(),
				b.Zrevrange().Key("z:k").Start(0).Stop(-1).Withscores().Xx().Cache(),
				b.Zrevrange().Key("z:k").Start(0).Stop(-1).Withscores().Xx().Build(),
				[]string{"ZREVRANGE", "z:k", "0", "-1", "WITHSCORES", "XX"},
			},
			{
				"ZREVRANGEBYLEX",
				b.Zrevrangebylex().Key("z:k").Max("+").Min("-").Limit(0, 5).Cache(),
				b.Zrevrangebylex().Key("z:k").Max("+").Min("-").Limit(0, 5).Xx().Cache(),
				b.Zrevrangebylex().Key("z:k").Max("+").Min("-").Limit(0, 5).Xx().Build(),
				[]string{"ZREVRANGEBYLEX", "z:k", "+", "-", "LIMIT", "0", "5", "XX"},
			},
			{
				"ZREVRANGEBYSCORE",
				b.Zrevrangebyscore().Key("z:k").Max("+inf").Min("-inf").Withscores().Limit(0, 5).Cache(),
				b.Zrevrangebyscore().Key("z:k").Max("+inf").Min("-inf").Withscores().Limit(0, 5).Xx().Cache(),
				b.Zrevrangebyscore().Key("z:k").Max("+inf").Min("-inf").Withscores().Limit(0, 5).Xx().Build(),
				[]string{"ZREVRANGEBYSCORE", "z:k", "+inf", "-inf", "WITHSCORES", "LIMIT", "0", "5", "XX"},
			},
		}
		for _, tc := range cases {
			if !reflect.DeepEqual(tc.cmd.Commands(), tc.want) {
				t.Fatalf("%s: got %v, want %v", tc.name, tc.cmd.Commands(), tc.want)
			}
			if !tc.cmd.IsReadOnly() || tc.cmd.IsWrite() {
				t.Fatalf("%s expected read-only", tc.name)
			}
			k1, ck1 := CacheKey(tc.base)
			k2, ck2 := CacheKey(tc.xx)
			if k1 != "z:k" || k2 != "z:k" || ck1 == ck2 {
				t.Fatalf("%s cache key collision: (%q,%q) vs (%q,%q)", tc.name, k1, ck1, k2, ck2)
			}
		}
	})
}
