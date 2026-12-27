package daemon

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/discovery"
)

const (
	ServiceConversation   = "product.v1.ConversationService"
	ServiceLanguageServer = "exa.language_server_pb.LanguageServerService"
	VerbosityProdUI       = "CLIENT_TRAJECTORY_VERBOSITY_PROD_UI"
	maxUnaryResponseBytes = 64 << 20
)

type Client struct {
	endpoint      discovery.DaemonEndpoint
	httpClient    *http.Client
	streamClient  *http.Client
	httpsFallback *http.Client
}

func rejectLoopbackRedirect(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

func NewClient(endpoint discovery.DaemonEndpoint) *Client {
	primaryTransport := loopbackTransport(endpoint.Scheme == "https")
	fallbackTransport := loopbackTransport(true)
	return &Client{
		endpoint: endpoint,
		httpClient: &http.Client{
			Timeout:       20 * time.Second,
			Transport:     primaryTransport,
			CheckRedirect: rejectLoopbackRedirect,
		},
		streamClient: &http.Client{
			Transport:     loopbackTransport(endpoint.Scheme == "https"),
			CheckRedirect: rejectLoopbackRedirect,
		},
		httpsFallback: &http.Client{
			Timeout:       20 * time.Second,
			Transport:     fallbackTransport,
			CheckRedirect: rejectLoopbackRedirect,
		},
	}
}

func (client *Client) Endpoint() discovery.DaemonEndpoint {
	return client.endpoint
}

func (client *Client) Close() {
	if client == nil {
		return
	}
	client.httpClient.CloseIdleConnections()
	client.streamClient.CloseIdleConnections()
	client.httpsFallback.CloseIdleConnections()
}

func loopbackTransport(insecureTLS bool) *http.Transport {
	transport := &http.Transport{
		Proxy:                 nil,
		MaxIdleConns:          8,
		IdleConnTimeout:       30 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
	}
	if insecureTLS {
		transport.TLSClientConfig = &tls.Config{
			InsecureSkipVerify: true, // Loopback 127.0.0.1 Antigravity daemon only.
		}
	}
	return transport
}

type connectErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (client *Client) CallUnary(ctx context.Context, serviceName string, method string, request any, response any) error {
	if client == nil || !client.endpoint.Reachable {
		return fmt.Errorf("Antigravity daemon is not running")
	}
	if request == nil {
		request = struct{}{}
	}
	payload, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("encode %s/%s request: %w", serviceName, method, err)
	}
	baseURL := client.endpoint.BaseURL()
	err = client.doUnary(ctx, client.httpClient, baseURL, serviceName, method, payload, response)
	if err != nil && client.endpoint.Scheme == "http" && client.endpoint.HTTPSPort > 0 && isTransportError(err) {
		fallbackURL := fmt.Sprintf("https://127.0.0.1:%d", client.endpoint.HTTPSPort)
		if fallbackErr := client.doUnary(ctx, client.httpsFallback, fallbackURL, serviceName, method, payload, response); fallbackErr == nil {
			return nil
		}
	}
	return err
}

type transportErr struct {
	inner error
}

func (err transportErr) Error() string { return err.inner.Error() }
func (err transportErr) Unwrap() error { return err.inner }

func isTransportError(err error) bool {
	_, ok := err.(transportErr)
	return ok
}

func (client *Client) doUnary(ctx context.Context, httpClient *http.Client, baseURL string, serviceName string, method string, payload []byte, response any) error {
	endpointURL := fmt.Sprintf("%s/%s/%s", baseURL, serviceName, method)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpointURL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build %s/%s request: %s", serviceName, method, client.redactSecret(err.Error()))
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Connect-Protocol-Version", "1")
	req.Header.Set("x-antigravity-csrf-token", client.endpoint.CSRFToken)
	req.Header.Del("Origin")

	resp, err := httpClient.Do(req)
	if err != nil {
		return transportErr{inner: fmt.Errorf("Antigravity daemon RPC %s/%s failed: %s", serviceName, method, client.redactSecret(err.Error()))}
	}
	defer resp.Body.Close()
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxUnaryResponseBytes))
	if readErr != nil {
		return fmt.Errorf("read %s/%s response: %s", serviceName, method, client.redactSecret(readErr.Error()))
	}
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return fmt.Errorf("Antigravity daemon %s/%s refused redirect (HTTP %d)", serviceName, method, resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		var rpcErr connectErrorPayload
		if json.Unmarshal(body, &rpcErr) == nil && (rpcErr.Code != "" || rpcErr.Message != "") {
			msg := strings.TrimSpace(rpcErr.Message)
			if msg == "" {
				msg = rpcErr.Code
			}
			return fmt.Errorf("Antigravity daemon %s/%s error (%s): %s", serviceName, method, rpcErr.Code, client.redactSecret(msg))
		}
		return fmt.Errorf("Antigravity daemon %s/%s returned HTTP %d", serviceName, method, resp.StatusCode)
	}
	if response == nil || len(bytes.TrimSpace(body)) == 0 {
		return nil
	}
	if err := json.Unmarshal(body, response); err != nil {
		return fmt.Errorf("decode %s/%s response: %s", serviceName, method, client.redactSecret(err.Error()))
	}
	return nil
}

func (client *Client) redactSecret(text string) string {
	if client == nil || client.endpoint.CSRFToken == "" {
		return text
	}
	return strings.ReplaceAll(text, client.endpoint.CSRFToken, "[redacted]")
}

func (client *Client) ListConversations(ctx context.Context, req ListConversationsRequest) (ListConversationsResponse, error) {
	var resp ListConversationsResponse
	err := client.CallUnary(ctx, ServiceConversation, "ListConversations", req, &resp)
	return resp, err
}

func (client *Client) CreateConversation(ctx context.Context, req CreateConversationRequest) (CreateConversationResponse, error) {
	var resp CreateConversationResponse
	err := client.CallUnary(ctx, ServiceConversation, "CreateConversation", req, &resp)
	return resp, err
}

func (client *Client) UpdateConversation(ctx context.Context, req UpdateConversationRequest) (Conversation, error) {
	var resp Conversation
	err := client.CallUnary(ctx, ServiceConversation, "UpdateConversation", req, &resp)
	return resp, err
}

func (client *Client) DeleteConversation(ctx context.Context, conversationID string) error {
	return client.CallUnary(ctx, ServiceConversation, "DeleteConversation", DeleteConversationRequest{
		ConversationID: conversationID,
	}, nil)
}

func (client *Client) GetAuthStatus(ctx context.Context) (GetAuthStatusResponse, error) {
	var resp GetAuthStatusResponse
	err := client.CallUnary(ctx, ServiceLanguageServer, "GetAuthStatus", struct{}{}, &resp)
	return resp, err
}

func (client *Client) GetLoadCodeAssist(ctx context.Context) (GetLoadCodeAssistResponse, error) {
	var resp GetLoadCodeAssistResponse
	err := client.CallUnary(ctx, ServiceLanguageServer, "GetLoadCodeAssist", struct{}{}, &resp)
	return resp, err
}

func (client *Client) GetUserStatus(ctx context.Context) (GetUserStatusResponse, error) {
	var resp GetUserStatusResponse
	err := client.CallUnary(ctx, ServiceLanguageServer, "GetUserStatus", struct{}{}, &resp)
	return resp, err
}

func (client *Client) GetCascadeModelConfigData(ctx context.Context) (GetCascadeModelConfigDataResponse, error) {
	var resp GetCascadeModelConfigDataResponse
	err := client.CallUnary(ctx, ServiceLanguageServer, "GetCascadeModelConfigData", struct{}{}, &resp)
	return resp, err
}

func (client *Client) GetAvailableModels(ctx context.Context) (GetAvailableModelsResponse, error) {
	var resp GetAvailableModelsResponse
	err := client.CallUnary(ctx, ServiceLanguageServer, "GetAvailableModels", struct{}{}, &resp)
	return resp, err
}

func (client *Client) RetrieveUserQuotaSummary(ctx context.Context) (RetrieveUserQuotaSummaryResponse, error) {
	var resp RetrieveUserQuotaSummaryResponse
	err := client.CallUnary(ctx, ServiceLanguageServer, "RetrieveUserQuotaSummary", struct{}{}, &resp)
	return resp, err
}

func (client *Client) GetCascadeTrajectorySteps(ctx context.Context, cascadeID string, stepOffset int) (GetCascadeTrajectoryStepsResponse, error) {
	var resp GetCascadeTrajectoryStepsResponse
	err := client.CallUnary(ctx, ServiceLanguageServer, "GetCascadeTrajectorySteps", GetCascadeTrajectoryStepsRequest{
		CascadeID:           cascadeID,
		StepOffset:          stepOffset,
		TrajectoryVerbosity: VerbosityProdUI,
	}, &resp)
	return resp, err
}

func (client *Client) GetCascadeTrajectoryGeneratorMetadata(ctx context.Context, cascadeID string, offset int) (GetCascadeTrajectoryGeneratorMetadataResponse, error) {
	var resp GetCascadeTrajectoryGeneratorMetadataResponse
	err := client.CallUnary(ctx, ServiceLanguageServer, "GetCascadeTrajectoryGeneratorMetadata", GetCascadeTrajectoryGeneratorMetadataRequest{
		CascadeID:               cascadeID,
		GeneratorMetadataOffset: offset,
		IncludeMessages:         false,
	}, &resp)
	return resp, err
}

func (client *Client) StartCascade(ctx context.Context, req StartCascadeRequest) (StartCascadeResponse, error) {
	var resp StartCascadeResponse
	err := client.CallUnary(ctx, ServiceLanguageServer, "StartCascade", req, &resp)
	return resp, err
}

func (client *Client) SendUserCascadeMessage(ctx context.Context, req SendUserCascadeMessageRequest) error {
	return client.CallUnary(ctx, ServiceLanguageServer, "SendUserCascadeMessage", req, nil)
}

func (client *Client) CancelCascadeInvocation(ctx context.Context, req CancelCascadeInvocationRequest) error {
	return client.CallUnary(ctx, ServiceLanguageServer, "CancelCascadeInvocation", req, nil)
}

func (client *Client) HandleCascadeUserInteraction(ctx context.Context, req HandleCascadeUserInteractionRequest) error {
	return client.CallUnary(ctx, ServiceLanguageServer, "HandleCascadeUserInteraction", req, nil)
}
