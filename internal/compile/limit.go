package compile

// Request limits per visitor, counted inside each Envoy.

import (
	"strconv"

	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	routev3 "github.com/envoyproxy/go-control-plane/envoy/config/route/v3"
	commonv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/common/ratelimit/v3"
	limitv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/local_ratelimit/v3"
	typev3 "github.com/envoyproxy/go-control-plane/envoy/type/v3"
	"google.golang.org/protobuf/types/known/anypb"

	"github.com/roobir/f12/internal/model"
)

// maxVisitors is how many visitors one limit remembers; the least recent one is forgotten first.
const maxVisitors = 10_000

// limitFilter counts by address. IPv6 visitors usually have a whole /64 network to choose
// addresses from, so that counts as one visitor.
func (c *compiler) limitFilter(site string, l *model.Limit) *anypb.Any {
	bucket := &typev3.TokenBucket{MaxTokens: u32(l.Requests).Value, TokensPerFill: u32(l.Requests), FillInterval: secs(l.Seconds)}
	always := &corev3.RuntimeFractionalPercent{DefaultValue: &typev3.FractionalPercent{Numerator: 100}}
	visitor := &routev3.RateLimit_Action{ActionSpecifier: &routev3.RateLimit_Action_MaskedRemoteAddress_{
		MaskedRemoteAddress: &routev3.RateLimit_Action_MaskedRemoteAddress{V4PrefixMaskLen: u32(32), V6PrefixMaskLen: u32(64)}}}
	return c.pack(&limitv3.LocalRateLimit{
		StatPrefix:     "site." + site,
		TokenBucket:    bucket, // required, but every request has an address and so its own bucket
		FilterEnabled:  always,
		FilterEnforced: always,
		RateLimits:     []*routev3.RateLimit{{Actions: []*routev3.RateLimit_Action{visitor}}},
		// An entry without a value gets a bucket for every value.
		Descriptors: []*commonv3.LocalRateLimitDescriptor{{TokenBucket: bucket,
			Entries: []*commonv3.RateLimitDescriptor_Entry{{Key: "masked_remote_address"}}}},
		MaxDynamicDescriptors:           u32(maxVisitors),
		AlwaysConsumeDefaultTokenBucket: boolean(false),
		RateLimitedAsResourceExhausted:  true,
		ResponseHeadersToAdd:            []*corev3.HeaderValueOption{setHeader("retry-after", strconv.Itoa(int(l.Wait().Seconds())))},
	})
}
