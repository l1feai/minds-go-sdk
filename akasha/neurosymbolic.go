package akasha

import (
	"context"
	"encoding/json"
)

// NeurosymbolicRuntimeClient provides neurosymbolic operations.
type NeurosymbolicRuntimeClient struct {
	runtime *RuntimeClient
}

// ReasoningResult represents a reasoning result.
type ReasoningResult struct {
	Answer     string         `json:"answer"`
	Confidence float64        `json:"confidence"`
	Evidence   []Evidence     `json:"evidence,omitempty"`
	Trace      []ReasonStep   `json:"trace,omitempty"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

// Evidence represents supporting evidence.
type Evidence struct {
	Source     string         `json:"source"`
	Content    string         `json:"content"`
	Relevance  float64        `json:"relevance"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

// ReasonStep represents a reasoning step.
type ReasonStep struct {
	Step       int            `json:"step"`
	Type       string         `json:"type"`
	Input      map[string]any `json:"input"`
	Output     map[string]any `json:"output"`
	Confidence float64        `json:"confidence"`
}

// Reason performs neurosymbolic reasoning.
func (c *NeurosymbolicRuntimeClient) Reason(ctx context.Context, query string, context map[string]any) (*ReasoningResult, error) {
	req := map[string]any{"query": query}
	if context != nil {
		req["context"] = context
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/neurosymbolic/reason", req)
	if err != nil {
		return nil, err
	}
	var result ReasoningResult
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Query performs a knowledge graph query with neural retrieval.
func (c *NeurosymbolicRuntimeClient) Query(ctx context.Context, query string, useNeural bool) ([]map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/neurosymbolic/query", map[string]any{
		"query":      query,
		"use_neural": useNeural,
	})
	if err != nil {
		return nil, err
	}
	var result struct {
		Results []map[string]any `json:"results"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Results, nil
}

// Infer performs inference with symbolic constraints.
func (c *NeurosymbolicRuntimeClient) Infer(ctx context.Context, premises []string, constraints []string) (*ReasoningResult, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/neurosymbolic/infer", map[string]any{
		"premises":    premises,
		"constraints": constraints,
	})
	if err != nil {
		return nil, err
	}
	var result ReasoningResult
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// AddKnowledge adds knowledge to the graph.
func (c *NeurosymbolicRuntimeClient) AddKnowledge(ctx context.Context, subject, predicate, object string, metadata map[string]any) (string, error) {
	req := map[string]any{
		"subject":   subject,
		"predicate": predicate,
		"object":    object,
	}
	if metadata != nil {
		req["metadata"] = metadata
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/neurosymbolic/knowledge", req)
	if err != nil {
		return "", err
	}
	var result struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", err
	}
	return result.ID, nil
}

// QueryKnowledge queries the knowledge graph.
func (c *NeurosymbolicRuntimeClient) QueryKnowledge(ctx context.Context, subject, predicate, object string) ([]map[string]any, error) {
	req := map[string]any{}
	if subject != "" {
		req["subject"] = subject
	}
	if predicate != "" {
		req["predicate"] = predicate
	}
	if object != "" {
		req["object"] = object
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/neurosymbolic/knowledge/query", req)
	if err != nil {
		return nil, err
	}
	var result struct {
		Triples []map[string]any `json:"triples"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Triples, nil
}

// Explain generates an explanation for a conclusion.
func (c *NeurosymbolicRuntimeClient) Explain(ctx context.Context, conclusion string, maxDepth int) ([]ReasonStep, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/neurosymbolic/explain", map[string]any{
		"conclusion": conclusion,
		"max_depth":  maxDepth,
	})
	if err != nil {
		return nil, err
	}
	var result struct {
		Steps []ReasonStep `json:"steps"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Steps, nil
}

// Validate validates a conclusion against knowledge.
func (c *NeurosymbolicRuntimeClient) Validate(ctx context.Context, conclusion string, evidence []string) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/neurosymbolic/validate", map[string]any{
		"conclusion": conclusion,
		"evidence":   evidence,
	})
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetStats returns neurosymbolic runtime statistics.
func (c *NeurosymbolicRuntimeClient) GetStats(ctx context.Context) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/neurosymbolic/stats", nil)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}
