package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func (s *MCPServer) handleCryptoNewsSearch(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	params := url.Values{}
	setString(params, args, "ticker", "ticker")
	setString(params, args, "query", "query")
	setAny(params, args, "sentiment_min", "sentiment_min")
	setAny(params, args, "sentiment_max", "sentiment_max")
	setAny(params, args, "significance_min", "significance_min")
	setAny(params, args, "significance_max", "significance_max")
	setString(params, args, "start_datetime", "start_datetime")
	setString(params, args, "end_datetime", "end_datetime")
	setString(params, args, "scopes", "scopes")
	setString(params, args, "categories", "categories")
	setBool(params, args, "analyzed", "analyzed")
	setPagination(params, args)
	return s.makeAPIRequest(ctx, "/news", params)
}

func (s *MCPServer) handleCryptoAnalytics(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	ticker, ok := args["ticker"].(string)
	if !ok || ticker == "" {
		return nil, fmt.Errorf("ticker is required for analytics")
	}
	params := url.Values{}
	params.Set("ticker", ticker)
	setString(params, args, "period", "period")
	setAny(params, args, "min_reach_score", "min_reach_score")
	setAny(params, args, "page", "page")
	setAny(params, args, "limit", "limit")
	return s.makeAPIRequest(ctx, "/analytics", params)
}

func (s *MCPServer) handleCryptoStories(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	params := url.Values{}
	setString(params, args, "ticker", "ticker")
	setString(params, args, "query", "query")
	setAny(params, args, "sentiment_min", "sentiment_min")
	setAny(params, args, "sentiment_max", "sentiment_max")
	setAny(params, args, "score_min", "score_min")
	setString(params, args, "start_datetime", "start_datetime")
	setString(params, args, "end_datetime", "end_datetime")
	setString(params, args, "scopes", "scopes")
	setString(params, args, "categories", "categories")
	setString(params, args, "status", "status")
	setPagination(params, args)
	return s.makeAPIRequest(ctx, "/stories", params)
}

func (s *MCPServer) handleCryptoRedditMonitor(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	params := url.Values{}
	setString(params, args, "query", "query")
	setString(params, args, "subreddit", "subreddit")
	setString(params, args, "ticker", "ticker")
	setAny(params, args, "impact_score_min", "impact_score_min")
	setAny(params, args, "impact_score_max", "impact_score_max")
	setAny(params, args, "sentiment_min", "sentiment_min")
	setAny(params, args, "sentiment_max", "sentiment_max")
	setAny(params, args, "upvotes_min", "upvotes_min")
	setAny(params, args, "comments_min", "comments_min")
	setString(params, args, "start_datetime", "start_datetime")
	setString(params, args, "end_datetime", "end_datetime")
	setPagination(params, args)
	return s.makeAPIRequest(ctx, "/reddit/posts", params)
}

func (s *MCPServer) handleCryptoYouTubeInsights(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	params := url.Values{}
	setString(params, args, "query", "query")
	setString(params, args, "channel_id", "channel_id")
	setString(params, args, "channel_name", "channel_name")
	setString(params, args, "ticker", "ticker")
	setAny(params, args, "engagement_score_min", "engagement_score_min")
	setAny(params, args, "engagement_score_max", "engagement_score_max")
	setAny(params, args, "views_min", "views_min")
	setAny(params, args, "views_max", "views_max")
	setAny(params, args, "likes_min", "likes_min")
	setAny(params, args, "subscriber_count_min", "subscriber_count_min")
	setString(params, args, "start_datetime", "start_datetime")
	setString(params, args, "end_datetime", "end_datetime")
	setPagination(params, args)
	return s.makeAPIRequest(ctx, "/youtube/videos", params)
}

func (s *MCPServer) handleCryptoPrices(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	symbol, ok := args["symbol"].(string)
	if !ok || symbol == "" {
		return nil, fmt.Errorf("symbol is required for price data")
	}
	params := url.Values{}
	setString(params, args, "start_date", "start_date")
	setString(params, args, "end_date", "end_date")
	setAny(params, args, "days", "days")
	setAny(params, args, "page", "page")
	setAny(params, args, "limit", "limit")
	setString(params, args, "order", "order")
	return s.makeAPIRequest(ctx, "/prices/"+strings.ToUpper(symbol), params)
}

func (s *MCPServer) handleCryptoTokens(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	params := url.Values{}
	setString(params, args, "symbol", "symbol")
	setString(params, args, "name", "name")
	setString(params, args, "category", "category")
	setAny(params, args, "market_cap_min", "market_cap_min")
	setAny(params, args, "market_cap_max", "market_cap_max")
	setAny(params, args, "rank_min", "rank_min")
	setAny(params, args, "rank_max", "rank_max")
	setBool(params, args, "has_binance_pair", "has_binance_pair")
	setPagination(params, args)
	return s.makeAPIRequest(ctx, "/tokens", params)
}

func (s *MCPServer) handleCryptoFlashPosts(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	params := url.Values{}
	setString(params, args, "ticker", "ticker")
	setString(params, args, "since", "since")
	setAny(params, args, "source_id", "source_id")
	setString(params, args, "source_name", "source_name")
	setString(params, args, "channel_ids", "channel_ids")
	setString(params, args, "start_date", "start_date")
	setString(params, args, "end_date", "end_date")
	setString(params, args, "sort_by", "sort_by")
	setString(params, args, "sort_order", "sort_order")
	setAny(params, args, "page", "page")
	setAny(params, args, "limit", "limit")
	return s.makeAPIRequest(ctx, "/flash", params)
}

// makeAPIRequest forwards a request to the CryptoMinute REST API.
func (s *MCPServer) makeAPIRequest(ctx context.Context, endpoint string, params url.Values) (interface{}, error) {
	apiBase := getEnvOrDefault("CM_API_BASE", "https://api.cryptominute.com")
	fullURL := apiBase + endpoint
	if len(params) > 0 {
		fullURL += "?" + params.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", "CryptoMinute-MCP/1.0")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var result interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	jsonData, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("marshal response: %w", err)
	}
	return string(jsonData), nil
}

// Parameter helpers

func setString(params url.Values, args map[string]interface{}, argKey, paramKey string) {
	if v, ok := args[argKey].(string); ok && v != "" {
		params.Set(paramKey, v)
	}
}

func setAny(params url.Values, args map[string]interface{}, argKey, paramKey string) {
	if v, ok := args[argKey]; ok {
		params.Set(paramKey, fmt.Sprintf("%v", v))
	}
}

func setBool(params url.Values, args map[string]interface{}, argKey, paramKey string) {
	if v, ok := args[argKey].(bool); ok {
		params.Set(paramKey, strconv.FormatBool(v))
	}
}

func setPagination(params url.Values, args map[string]interface{}) {
	setAny(params, args, "page", "page")
	setAny(params, args, "limit", "limit")
	setString(params, args, "sort", "sort")
	setString(params, args, "order", "order")
}
