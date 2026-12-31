package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/airiclenz/apogee/internal/boundedio"
)

type ollamaDiscoveredModel struct {
	Name          string `json:"name"`
	Model         string `json:"model"`
	ContextLength int    `json:"context_length"`
}

type ollamaModelList struct {
	Models []ollamaDiscoveredModel `json:"models"`
}

type ollamaModelDetails struct {
	Capabilities []string `json:"capabilities"`
	Parameters   string   `json:"parameters"`
}

func (m ollamaDiscoveredModel) modelID() string {
	if m.Model != "" {
		return m.Model
	}
	return m.Name
}

func (m ollamaModelDetails) supportsThinking() bool {
	for _, capability := range m.Capabilities {
		if capability == "thinking" {
			return true
		}
	}
	return false
}

func (c *Client) ollamaDiscoveryRequest(
	ctx context.Context,
	method string,
	endpoint string,
	payload any,
	target any,
) error {
	var body bytes.Buffer

	if payload != nil {
		if err := json.NewEncoder(&body).Encode(payload); err != nil {
			return fmt.Errorf("ollama discovery encode: %w", err)
		}
	}

	req, err := http.NewRequestWithContext(
		ctx, method, c.baseURL+endpoint, &body,
	)
	if err != nil {
		return &TransportError{err: err}
	}

	c.setAuth(req.Header)

	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return &TransportError{err: err}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return &discoveryStatusError{
			status:  &StatusError{Code: resp.StatusCode},
			loading: isLoadingReply(resp),
		}
	}

	if err := boundedio.NewJSONDecoder(
		resp.Body, maxResponseBodyBytes,
	).Decode(target); err != nil {
		return fmt.Errorf("ollama discovery decode: %w", err)
	}

	return nil
}

func (c *Client) discoverOllama(ctx context.Context) (ModelInfo, error) {
	var installed ollamaModelList

	if err := c.ollamaDiscoveryRequest(
		ctx, http.MethodGet, "/api/tags", nil, &installed,
	); err != nil {
		return ModelInfo{}, err
	}

	var info ModelInfo
	seen := make(map[string]bool)

	for _, model := range installed.Models {
		id := model.modelID()

		if id == "" || seen[id] {
			continue
		}

		seen[id] = true

		info.AvailableModels = append(
			info.AvailableModels,
			DiscoveredModel{ID: id, DisplayName: id},
		)
	}

	var running ollamaModelList

	if err := c.ollamaDiscoveryRequest(
		ctx, http.MethodGet, "/api/ps", nil, &running,
	); err == nil {
		windows := make(map[string]int)

		for _, model := range running.Models {
			if model.ContextLength > 0 {
				windows[model.modelID()] = model.ContextLength
			}
		}

		for i := range info.AvailableModels {
			model := &info.AvailableModels[i]
			model.ContextWindow = windows[model.ID]
		}
	}

	info.ActiveModel, info.ContextWindow, info.Resolution =
		resolveHint(info.AvailableModels, c.activeModel())

	if info.ActiveModel == "" {
		return ModelInfo{}, fmt.Errorf(
			"ollama discovery: server returned no models",
		)
	}

	var details ollamaModelDetails

	if err := c.ollamaDiscoveryRequest(
		ctx, http.MethodPost, "/api/show",
		map[string]string{"model": info.ActiveModel},
		&details,
	); err == nil && details.supportsThinking() {
		info.EffortSupport = EffortSupport{
			Supported: true,
			Dialect:   EffortDialectOllama,
			Efforts:   []string{"off", "high"},
		}
	}

	info.EffortSupport = forceEffortDialect(
		c.effortDialect, info.EffortSupport,
	)

	for i := range info.AvailableModels {
		if info.AvailableModels[i].ID == info.ActiveModel {
			info.AvailableModels[i].EffortSupport = info.EffortSupport
		}
	}

	return info, nil
}
