package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/daemon"
	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/discovery"
	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/usage"
	_ "modernc.org/sqlite"
)

type mockDaemonFixture struct {
	server          *httptest.Server
	csrf            string
	mu              sync.Mutex
	paygoMode       bool
	lastInteraction *daemon.HandleCascadeUserInteractionRequest
	lastManage      *daemon.UpdateConversationRequest
	lastDeletedID   string
	lastCancelledID string
	lastSentPrompt  string
	conversations   []daemon.Conversation
	trajectorySteps map[string][]daemon.TrajectoryStep
	streamReleaseCh chan struct{}
}

func newMockDaemonFixture(tester *testing.T, homeDir string) *mockDaemonFixture {
	tester.Helper()
	fix := &mockDaemonFixture{
		csrf:            "super-secret-csrf-token-999",
		paygoMode:       true,
		streamReleaseCh: make(chan struct{}),
		conversations: []daemon.Conversation{
			{
				ID: "conv-live-1",
				Metadata: daemon.ConversationMetadata{
					CreateTime: "2026-12-27T08:00:00Z",
					ProjectID:  "proj-alpha",
				},
				Annotations: daemon.ConversationAnnotations{
					Title: "Live Cascade Thread",
				},
				State: daemon.ConversationState{
					Summary:    "Refactored build pipeline",
					RunState:   "RUN_STATE_IDLE",
					UpdateTime: "2026-12-27T09:00:00Z",
				},
			},
		},
		trajectorySteps: map[string][]daemon.TrajectoryStep{
			"conv-live-1": {
				{
					Type:   "CORTEX_STEP_TYPE_USER_INPUT",
					Status: "CORTEX_STEP_STATUS_DONE",
					Metadata: daemon.StepMetadata{
						CreatedAt: "2026-12-27T08:00:00Z",
						SourceTrajectoryStepInfo: &daemon.SourceTrajectoryStepInfo{
							TrajectoryID: "traj-1",
							StepIndex:    0,
						},
					},
					UserInput: &daemon.StepUserInput{
						Items: []daemon.PromptPart{{Text: "Run tests and fix build"}},
					},
				},
				{
					Type:   "CORTEX_STEP_TYPE_PLANNER_RESPONSE",
					Status: "CORTEX_STEP_STATUS_DONE",
					Metadata: daemon.StepMetadata{
						CreatedAt:      "2026-12-27T08:00:02Z",
						GeneratorModel: "MODEL_GEMINI_2_5_PRO",
					},
					PlannerResponse: &daemon.StepPlannerResponse{
						Thinking: "Inspecting test command first.",
						Response: "I will run the unit tests now.",
					},
				},
				{
					Type:   "CORTEX_STEP_TYPE_RUN_COMMAND",
					Status: "CORTEX_STEP_STATUS_WAITING",
					Metadata: daemon.StepMetadata{
						CreatedAt: "2026-12-27T08:00:03Z",
						SourceTrajectoryStepInfo: &daemon.SourceTrajectoryStepInfo{
							TrajectoryID: "traj-1",
							StepIndex:    2,
						},
					},
					RunCommand: &daemon.StepRunCommand{
						ProposedCommandLine: "go test ./...",
						CWD:                 "/workspace/alpha",
					},
					RequestedInteraction: map[string]json.RawMessage{
						"runCommand": json.RawMessage(`{"proposedCommandLine":"go test ./...","cwd":"/workspace/alpha"}`),
					},
				},
			},
			"conv-browser": {
				{
					Type:   "CORTEX_STEP_TYPE_GENERIC",
					Status: "CORTEX_STEP_STATUS_WAITING",
					Metadata: daemon.StepMetadata{
						SourceTrajectoryStepInfo: &daemon.SourceTrajectoryStepInfo{
							TrajectoryID: "traj-browser",
							StepIndex:    1,
						},
					},
					RequestedInteraction: map[string]json.RawMessage{
						"browserSetup": json.RawMessage(`{"reason":"sign in required"}`),
					},
				},
			},
			"conv-question": {
				{
					Type:   "CORTEX_STEP_TYPE_ASK_QUESTION",
					Status: "CORTEX_STEP_STATUS_WAITING",
					Metadata: daemon.StepMetadata{
						SourceTrajectoryStepInfo: &daemon.SourceTrajectoryStepInfo{
							TrajectoryID: "traj-q",
							StepIndex:    4,
						},
					},
					AskQuestion: &daemon.StepAskQuestion{
						Questions: []daemon.AskQuestionItem{
							{
								ID:       "q1",
								Question: "Choose target environment?",
								Options: []daemon.AskQuestionOption{
									{ID: "opt-dev", Label: "Dev"},
									{ID: "opt-prod", Label: "Prod"},
								},
							},
						},
					},
					RequestedInteraction: map[string]json.RawMessage{
						"askQuestion": json.RawMessage(`{}`),
					},
				},
			},
		},
	}

	fix.server = httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/healthz" {
			writer.WriteHeader(http.StatusOK)
			_, _ = writer.Write([]byte("ok"))
			return
		}
		if req.Header.Get("Origin") != "" {
			http.Error(writer, "unexpected Origin header", http.StatusBadRequest)
			return
		}
		if req.Header.Get("x-antigravity-csrf-token") != fix.csrf {
			http.Error(writer, "unauthorized", http.StatusUnauthorized)
			return
		}

		switch req.URL.Path {
		case "/" + daemon.ServiceConversation + "/ListConversations":
			fix.mu.Lock()
			convs := append([]daemon.Conversation(nil), fix.conversations...)
			fix.mu.Unlock()
			_ = json.NewEncoder(writer).Encode(daemon.ListConversationsResponse{Conversations: convs})

		case "/" + daemon.ServiceConversation + "/UpdateConversation":
			var body daemon.UpdateConversationRequest
			_ = json.NewDecoder(req.Body).Decode(&body)
			fix.mu.Lock()
			fix.lastManage = &body
			fix.mu.Unlock()
			_ = json.NewEncoder(writer).Encode(daemon.Conversation{
				ID:          body.ConversationID,
				Annotations: body.Annotations,
			})

		case "/" + daemon.ServiceConversation + "/DeleteConversation":
			var body daemon.DeleteConversationRequest
			_ = json.NewDecoder(req.Body).Decode(&body)
			fix.mu.Lock()
			fix.lastDeletedID = body.ConversationID
			fix.mu.Unlock()
			_, _ = writer.Write([]byte(`{}`))

		case "/" + daemon.ServiceLanguageServer + "/GetAuthStatus":
			_ = json.NewEncoder(writer).Encode(map[string]any{
				"authResult": map[string]any{
					"hasValidAuth": true,
					"isGcpTos":     true,
					"projectId":    "gcp-proj-123",
					"location":     "us-central1",
				},
			})

		case "/" + daemon.ServiceLanguageServer + "/GetLoadCodeAssist":
			fix.mu.Lock()
			paygo := fix.paygoMode
			fix.mu.Unlock()
			if paygo {
				_ = json.NewEncoder(writer).Encode(map[string]any{
					"response": map[string]any{
						"currentTier": map[string]any{
							"id":         "agy-business-paygo-tier",
							"name":       "Agent Platform",
							"usesGcpTos": true,
						},
						"cloudaicompanionProject": "gcp-proj-123",
					},
				})
			} else {
				_ = json.NewEncoder(writer).Encode(map[string]any{
					"response": map[string]any{
						"currentTier": map[string]any{
							"id":         "pro-tier",
							"name":       "Pro Subscription",
							"usesGcpTos": false,
						},
					},
				})
			}

		case "/" + daemon.ServiceLanguageServer + "/GetUserStatus":
			fix.mu.Lock()
			paygo := fix.paygoMode
			fix.mu.Unlock()
			if paygo {
				_ = json.NewEncoder(writer).Encode(map[string]any{
					"userStatus": map[string]any{
						"name":  "Ada Lovelace",
						"email": "ada@example.com",
					},
				})
			} else {
				_ = json.NewEncoder(writer).Encode(map[string]any{
					"userStatus": map[string]any{
						"name":  "Ada Lovelace",
						"email": "ada@example.com",
						"planStatus": map[string]any{
							"planInfo": map[string]any{
								"planName":             "Antigravity Pro",
								"monthlyPromptCredits": "500",
							},
							"availablePromptCredits": "410",
						},
					},
				})
			}

		case "/" + daemon.ServiceLanguageServer + "/RetrieveUserQuotaSummary":
			fix.mu.Lock()
			paygo := fix.paygoMode
			fix.mu.Unlock()
			if paygo {
				_, _ = writer.Write([]byte(`{"response":{}}`))
			} else {
				_ = json.NewEncoder(writer).Encode(map[string]any{
					"response": map[string]any{
						"buckets": []map[string]any{
							{
								"bucketId":          "gemini-pro",
								"displayName":       "Gemini 2.5 Pro",
								"window":            "5h",
								"remainingFraction": 0.72,
								"resetTime":         "2026-12-27T14:00:00Z",
							},
						},
					},
				})
			}

		case "/" + daemon.ServiceLanguageServer + "/GetCascadeModelConfigData":
			_ = json.NewEncoder(writer).Encode(map[string]any{
				"clientModelConfigs": []map[string]any{
					{
						"label":          "Gemini 2.5 Pro",
						"modelOrAlias":   map[string]any{"model": "MODEL_GEMINI_2_5_PRO", "alias": "gemini-pro"},
						"supportsImages": true,
						"tagTitle":       "Recommended",
					},
				},
				"defaultOverrideModelConfig": map[string]any{
					"modelOrAlias": map[string]any{"model": "MODEL_GEMINI_2_5_PRO"},
				},
			})

		case "/" + daemon.ServiceLanguageServer + "/GetAvailableModels":
			_ = json.NewEncoder(writer).Encode(map[string]any{
				"response": map[string]any{
					"models": map[string]any{
						"MODEL_GEMINI_2_5_PRO": map[string]any{
							"displayName":      "Gemini 2.5 Pro",
							"supportsThinking": true,
							"maxTokens":        "1000000",
							"maxOutputTokens":  "65536",
							"model":            "MODEL_GEMINI_2_5_PRO",
						},
					},
				},
			})

		case "/" + daemon.ServiceLanguageServer + "/GetCascadeTrajectorySteps":
			var body daemon.GetCascadeTrajectoryStepsRequest
			_ = json.NewDecoder(req.Body).Decode(&body)
			fix.mu.Lock()
			steps, ok := fix.trajectorySteps[body.CascadeID]
			fix.mu.Unlock()
			if !ok {
				writer.WriteHeader(http.StatusNotFound)
				_, _ = writer.Write([]byte(`{"code":"not_found","message":"cascade not found"}`))
				return
			}
			_ = json.NewEncoder(writer).Encode(daemon.GetCascadeTrajectoryStepsResponse{Steps: steps})

		case "/" + daemon.ServiceLanguageServer + "/GetCascadeTrajectoryGeneratorMetadata":
			_ = json.NewEncoder(writer).Encode(map[string]any{
				"generatorMetadata": []map[string]any{
					{
						"stepIndices": []int{1},
						"chatModel": map[string]any{
							"model":            "MODEL_GEMINI_2_5_PRO",
							"modelDisplayName": "Gemini 2.5 Pro",
							"usage": map[string]any{
								"inputTokens":     "1200",
								"outputTokens":    "350",
								"cacheReadTokens": "400",
							},
							"chatStartMetadata": map[string]any{
								"contextWindowMetadata": map[string]any{
									"estimatedTokensUsed": "4800",
									"maxContextTokens":    "1000000",
								},
							},
						},
					},
				},
			})

		case "/" + daemon.ServiceLanguageServer + "/StartCascade":
			_ = json.NewEncoder(writer).Encode(daemon.StartCascadeResponse{CascadeID: "conv-new-1"})

		case "/" + daemon.ServiceLanguageServer + "/SendUserCascadeMessage":
			var body daemon.SendUserCascadeMessageRequest
			_ = json.NewDecoder(req.Body).Decode(&body)
			fix.mu.Lock()
			if len(body.Items) > 0 {
				fix.lastSentPrompt = body.Items[0].Text
			}
			fix.mu.Unlock()
			_, _ = writer.Write([]byte(`{}`))

		case "/" + daemon.ServiceLanguageServer + "/CancelCascadeInvocation":
			var body daemon.CancelCascadeInvocationRequest
			_ = json.NewDecoder(req.Body).Decode(&body)
			fix.mu.Lock()
			fix.lastCancelledID = body.CascadeID
			fix.mu.Unlock()
			_, _ = writer.Write([]byte(`{}`))

		case "/" + daemon.ServiceLanguageServer + "/HandleCascadeUserInteraction":
			var body daemon.HandleCascadeUserInteractionRequest
			_ = json.NewDecoder(req.Body).Decode(&body)
			fix.mu.Lock()
			fix.lastInteraction = &body
			fix.mu.Unlock()
			_, _ = writer.Write([]byte(`{}`))

		case "/" + daemon.ServiceLanguageServer + "/StreamAgentStateUpdates":
			writer.Header().Set("Content-Type", "application/connect+json")
			frame1, _ := json.Marshal(map[string]any{
				"update": map[string]any{
					"status": "CASCADE_RUN_STATUS_RUNNING",
					"mainTrajectoryUpdate": map[string]any{
						"trajectoryId": "traj-stream-1",
						"stepsUpdate": map[string]any{
							"stepOffset": 1,
							"steps": []map[string]any{
								{
									"type":   "CORTEX_STEP_TYPE_PLANNER_RESPONSE",
									"status": "CORTEX_STEP_STATUS_RUNNING",
									"plannerResponse": map[string]any{
										"response": "Streaming token update",
									},
								},
							},
						},
					},
				},
			})
			_, _ = writer.Write(daemon.EncodeConnectEnvelope(0, frame1))
			if flusher, ok := writer.(http.Flusher); ok {
				flusher.Flush()
			}
			select {
			case <-req.Context().Done():
			case <-fix.streamReleaseCh:
				_, _ = writer.Write(daemon.EncodeConnectEnvelope(0x02, []byte(`{}`)))
			}

		default:
			http.NotFound(writer, req)
		}
	}))

	parsed, _ := url.Parse(fix.server.URL)
	port, _ := strconv.Atoi(parsed.Port())
	daemonDir := filepath.Join(homeDir, "daemon")
	if err := os.MkdirAll(daemonDir, 0o755); err != nil {
		tester.Fatalf("mkdir daemon: %v", err)
	}
	descRaw, _ := json.Marshal(discovery.DaemonDescriptor{
		PID:       os.Getpid(),
		HTTPPort:  port,
		LSVersion: "2.41.1",
		CSRFToken: fix.csrf,
	})
	if err := os.WriteFile(filepath.Join(daemonDir, "hub_12345.json"), descRaw, 0o600); err != nil {
		tester.Fatalf("write hub descriptor: %v", err)
	}
	return fix
}

func (fix *mockDaemonFixture) Close() {
	close(fix.streamReleaseCh)
	fix.server.Close()
}

func seedOfflineFixture(tester *testing.T, userRoot string) string {
	tester.Helper()
	homeDir := filepath.Join(userRoot, ".gemini", "antigravity")
	configDir := filepath.Join(userRoot, ".gemini", "config")
	projectsDir := filepath.Join(configDir, "projects")
	annDir := filepath.Join(homeDir, "annotations")
	logsDir := filepath.Join(homeDir, "brain", "conv-offline-1", ".system_generated", "logs")
	for _, dir := range []string{homeDir, projectsDir, annDir, logsDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			tester.Fatalf("mkdir %s: %v", dir, err)
		}
	}
	if err := os.WriteFile(filepath.Join(configDir, "config.json"), []byte(`{"userSettings":{"autoExecutionPolicy":"review","permissionPreset":"balanced","enableTerminalSandbox":true,"gcpRegion":"us-central1"}}`), 0o644); err != nil {
		tester.Fatalf("write config.json: %v", err)
	}
	if err := os.WriteFile(filepath.Join(projectsDir, "proj-alpha.json"), []byte(`{"id":"proj-alpha","name":"Alpha Workspace","projectResources":{"resources":[{"gitFolder":{"folderUri":"file:///workspace/alpha","defaultBranch":"main"}}]}}`), 0o644); err != nil {
		tester.Fatalf("write project: %v", err)
	}
	if err := os.WriteFile(filepath.Join(annDir, "conv-offline-1.pbtxt"), []byte("title: \"Annotated Offline Title\"\npinned: true\n"), 0o644); err != nil {
		tester.Fatalf("write annotation: %v", err)
	}
	yesterday := time.Now().UTC().Add(-24 * time.Hour)
	ts0 := yesterday.Format(time.RFC3339)
	ts1 := yesterday.Add(5 * time.Second).Format(time.RFC3339)
	transcript := strings.Join([]string{
		`{"step_index":0,"type":"USER_INPUT","text":"Inspect offline logs","created_at":"` + ts0 + `"}`,
		`{"step_index":1,"type":"PLANNER_RESPONSE","thinking":"Checking logs","response":"Found 2 warnings.","model":"gemini-2.5-pro","input_tokens":"500","output_tokens":"150","cache_read_tokens":"100","created_at":"` + ts1 + `"}`,
	}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(logsDir, "transcript_full.jsonl"), []byte(transcript), 0o644); err != nil {
		tester.Fatalf("write transcript: %v", err)
	}

	dbPath := filepath.Join(homeDir, "conversation_summaries.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		tester.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()
	_, err = db.Exec(`
		CREATE TABLE conversation_summaries (
			conversation_id TEXT PRIMARY KEY,
			title TEXT,
			preview TEXT,
			step_count INTEGER,
			last_modified_time TEXT,
			workspace_uris TEXT,
			status TEXT,
			source TEXT,
			project_id TEXT,
			parent_conversation_id TEXT,
			nesting_depth INTEGER,
			not_fully_idle INTEGER,
			killed INTEGER,
			last_user_input_time TEXT
		);
		INSERT INTO conversation_summaries VALUES
			('conv-offline-1', 'Raw Title', 'Inspect offline logs', 2, '2026-12-26 10:00:05.1234567+00:00', '["file:///workspace/alpha"]', 'done', 'cascade', 'proj-alpha', '', 0, 0, 0, '2026-12-26 10:00:00+00:00'),
			('conv-subagent-1', 'Hidden Subagent', 'Child task', 1, '2026-12-26 10:01:00+00:00', '[]', 'done', 'cascade', '', 'conv-offline-1', 1, 0, 0, '0001-01-01 00:00:00+00:00');
	`)
	if err != nil {
		tester.Fatalf("seed sqlite: %v", err)
	}
	return homeDir
}

func TestServiceOfflineModeAndSQLiteFallback(tester *testing.T) {
	userRoot := tester.TempDir()
	seedOfflineFixture(tester, userRoot)
	env := discovery.EnvSnapshot{HomeDir: userRoot}
	svc := New(Options{Env: &env, IncludeWSL: false})
	defer svc.Close()

	overviewRaw, err := svc.Dispatch(context.Background(), "antigravity.overview", json.RawMessage(`{}`), CallContext{})
	if err != nil {
		tester.Fatalf("overview failed: %v", err)
	}
	overview := overviewRaw.(OverviewDTO)
	if overview.Connected || len(overview.Homes) != 1 || !overview.Homes[0].OfflineStoreAvailable || len(overview.Projects) != 1 {
		tester.Fatalf("unexpected offline overview: %+v", overview)
	}

	listRaw, err := svc.Dispatch(context.Background(), "antigravity.threads.list", json.RawMessage(`{}`), CallContext{})
	if err != nil {
		tester.Fatalf("threads.list failed: %v", err)
	}
	list := listRaw.(ThreadsListDTO)
	if list.DaemonRunning || len(list.Items) != 1 || list.Items[0].Title != "Annotated Offline Title" || !list.Items[0].Pinned {
		tester.Fatalf("unexpected offline threads list: %+v", list)
	}

	readRaw, err := svc.Dispatch(context.Background(), "antigravity.thread.read", json.RawMessage(`{"threadId":"conv-offline-1"}`), CallContext{})
	if err != nil {
		tester.Fatalf("thread.read failed: %v", err)
	}
	readDTO := readRaw.(ThreadReadDTO)
	if readDTO.Source != "transcript" || len(readDTO.Turns) != 1 || len(readDTO.Turns[0].Items) != 3 {
		tester.Fatalf("unexpected offline transcript read: %+v", readDTO)
	}

	if _, err := svc.Dispatch(context.Background(), "antigravity.thread.start", json.RawMessage(`{"prompt":"hello"}`), CallContext{}); err == nil {
		tester.Fatalf("expected thread.start to fail when daemon is offline")
	}
}

func TestServiceOnlineDaemonAllToolsAndQuotaAccuracy(tester *testing.T) {
	userRoot := tester.TempDir()
	homeDir := seedOfflineFixture(tester, userRoot)
	fix := newMockDaemonFixture(tester, homeDir)
	defer fix.Close()

	env := discovery.EnvSnapshot{HomeDir: userRoot}
	svc := New(Options{
		Env:        &env,
		IncludeWSL: false,
		DaemonProbeOpts: discovery.DaemonProbeOptions{
			CheckPID: func(int) bool { return true },
		},
	})
	defer svc.Close()

	overviewRaw, err := svc.Dispatch(context.Background(), "antigravity.overview", json.RawMessage(`{}`), CallContext{})
	if err != nil {
		tester.Fatalf("overview error: %v", err)
	}
	overviewJSON, _ := json.Marshal(overviewRaw)
	if strings.Contains(string(overviewJSON), fix.csrf) {
		tester.Fatalf("CSRF token leaked in overview JSON!")
	}
	overview := overviewRaw.(OverviewDTO)
	if !overview.Connected || !overview.Homes[0].DaemonRunning || overview.Homes[0].LSVersion != "2.41.1" {
		tester.Fatalf("unexpected online overview: %+v", overview)
	}

	accRaw, err := svc.Dispatch(context.Background(), "antigravity.account.status", json.RawMessage(`{"refresh":true}`), CallContext{})
	if err != nil {
		tester.Fatalf("account.status error: %v", err)
	}
	acc := accRaw.(AccountStatusDTO)
	if acc.BillingMode != usage.BillingModeGCPPaygo || acc.QuotaAvailable || len(acc.Buckets) != 0 {
		tester.Fatalf("expected PAYG without fake quota buckets, got: %+v", acc)
	}
	if acc.LocalStats.TotalTokens != 650 {
		tester.Fatalf("expected 650 local tokens from transcript, got %d", acc.LocalStats.TotalTokens)
	}

	fix.mu.Lock()
	fix.paygoMode = false
	fix.mu.Unlock()
	accSubRaw, err := svc.Dispatch(context.Background(), "antigravity.account.status", json.RawMessage(`{}`), CallContext{})
	if err != nil {
		tester.Fatalf("account.status subscription error: %v", err)
	}
	accSub := accSubRaw.(AccountStatusDTO)
	if accSub.BillingMode != usage.BillingModeSubscription || !accSub.QuotaAvailable || len(accSub.Buckets) != 1 || accSub.PromptCredits == nil {
		tester.Fatalf("expected subscription quota and credits, got: %+v", accSub)
	}

	modelsRaw, err := svc.Dispatch(context.Background(), "antigravity.models.list", json.RawMessage(`{}`), CallContext{})
	if err != nil {
		tester.Fatalf("models.list error: %v", err)
	}
	models := modelsRaw.(ModelsListDTO)
	if models.DefaultModel != "MODEL_GEMINI_2_5_PRO" || len(models.Models) != 1 || !models.Models[0].SupportsThinking {
		tester.Fatalf("unexpected models list: %+v", models)
	}

	listRaw, err := svc.Dispatch(context.Background(), "antigravity.threads.list", json.RawMessage(`{}`), CallContext{})
	if err != nil {
		tester.Fatalf("threads.list error: %v", err)
	}
	list := listRaw.(ThreadsListDTO)
	if !list.DaemonRunning || len(list.Items) != 2 {
		tester.Fatalf("expected 2 merged threads, got: %+v", list)
	}

	readRaw, err := svc.Dispatch(context.Background(), "antigravity.thread.read", json.RawMessage(`{"threadId":"conv-live-1"}`), CallContext{})
	if err != nil {
		tester.Fatalf("thread.read error: %v", err)
	}
	readDTO := readRaw.(ThreadReadDTO)
	if readDTO.Source != "daemon" || readDTO.ContextUsage == nil || readDTO.ContextUsage.InputTokens != 1200 {
		tester.Fatalf("unexpected thread.read context: %+v", readDTO)
	}
	if len(readDTO.PendingApprovals) != 1 || readDTO.PendingApprovals[0].Kind != "run_command" || !readDTO.PendingApprovals[0].Supported {
		tester.Fatalf("expected 1 run_command approval, got: %+v", readDTO.PendingApprovals)
	}

	statusRaw, err := svc.Dispatch(context.Background(), "antigravity.task.status", json.RawMessage(`{"threadId":"conv-live-1"}`), CallContext{})
	if err != nil {
		tester.Fatalf("task.status error: %v", err)
	}
	status := statusRaw.(TaskStatusDTO)
	if status.RunState != "waiting" || status.PendingApprovalCount != 1 {
		tester.Fatalf("unexpected task.status: %+v", status)
	}

	approvalID := readDTO.PendingApprovals[0].ApprovalID
	approveArgs, _ := json.Marshal(map[string]any{
		"threadId":   "conv-live-1",
		"approvalId": approvalID,
		"decision":   "allow",
	})
	if _, err := svc.Dispatch(context.Background(), "antigravity.approval.respond", approveArgs, CallContext{}); err != nil {
		tester.Fatalf("approval.respond run_command failed: %v", err)
	}
	fix.mu.Lock()
	lastInt := fix.lastInteraction
	fix.mu.Unlock()
	if lastInt == nil || lastInt.Interaction.RunCommand == nil || !lastInt.Interaction.RunCommand.Confirm || lastInt.Interaction.TrajectoryID != "traj-1" || lastInt.Interaction.StepIndex != 2 {
		tester.Fatalf("unexpected runCommand interaction: %+v", lastInt)
	}

	qReadRaw, _ := svc.Dispatch(context.Background(), "antigravity.thread.read", json.RawMessage(`{"threadId":"conv-question"}`), CallContext{})
	qApproval := qReadRaw.(ThreadReadDTO).PendingApprovals[0]
	qArgs, _ := json.Marshal(map[string]any{
		"threadId":   "conv-question",
		"approvalId": qApproval.ApprovalID,
		"decision":   "submit",
		"answers":    map[string]any{"q1": "opt-dev"},
	})
	if _, err := svc.Dispatch(context.Background(), "antigravity.approval.respond", qArgs, CallContext{}); err != nil {
		tester.Fatalf("approval.respond ask_question failed: %v", err)
	}
	fix.mu.Lock()
	lastQ := fix.lastInteraction
	fix.mu.Unlock()
	if lastQ == nil || lastQ.Interaction.AskQuestion == nil || len(lastQ.Interaction.AskQuestion.Responses) != 1 || len(lastQ.Interaction.AskQuestion.Responses[0].SelectedOptionIDs) != 1 || lastQ.Interaction.AskQuestion.Responses[0].SelectedOptionIDs[0] != "opt-dev" {
		tester.Fatalf("unexpected askQuestion interaction: %+v", lastQ)
	}

	bReadRaw, _ := svc.Dispatch(context.Background(), "antigravity.thread.read", json.RawMessage(`{"threadId":"conv-browser"}`), CallContext{})
	bApproval := bReadRaw.(ThreadReadDTO).PendingApprovals[0]
	if bApproval.Supported || bApproval.Kind != "browser_setup" {
		tester.Fatalf("expected unsupported browser_setup approval, got: %+v", bApproval)
	}
	bArgs, _ := json.Marshal(map[string]any{
		"threadId":   "conv-browser",
		"approvalId": bApproval.ApprovalID,
		"decision":   "allow",
	})
	if _, err := svc.Dispatch(context.Background(), "antigravity.approval.respond", bArgs, CallContext{}); err == nil || !strings.Contains(err.Error(), "Antigravity App") {
		tester.Fatalf("expected clear Antigravity App error for browser_setup, got: %v", err)
	}

	startRaw, err := svc.Dispatch(context.Background(), "antigravity.thread.start", json.RawMessage(`{"projectId":"proj-alpha","prompt":"Build release","model":"MODEL_GEMINI_2_5_PRO"}`), CallContext{})
	if err != nil {
		tester.Fatalf("thread.start failed: %v", err)
	}
	started := startRaw.(TurnStartResultDTO)
	if started.ThreadID != "conv-new-1" || !started.Accepted {
		tester.Fatalf("unexpected thread.start result: %+v", started)
	}

	var polled TurnPollDTO
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		pollRaw, pollErr := svc.Dispatch(context.Background(), "antigravity.turn.poll", json.RawMessage(`{"threadId":"conv-new-1","afterCursor":0}`), CallContext{})
		if pollErr != nil {
			tester.Fatalf("turn.poll error: %v", pollErr)
		}
		polled = pollRaw.(TurnPollDTO)
		if len(polled.Events) > 0 {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if len(polled.Events) == 0 || polled.RunState != "running" {
		tester.Fatalf("expected streaming poll events, got: %+v", polled)
	}

	if _, err := svc.Dispatch(context.Background(), "antigravity.turn.send", json.RawMessage(`{"threadId":"conv-new-1","prompt":"Follow-up"}`), CallContext{}); err != nil {
		tester.Fatalf("turn.send failed: %v", err)
	}
	if _, err := svc.Dispatch(context.Background(), "antigravity.turn.cancel", json.RawMessage(`{"threadId":"conv-new-1"}`), CallContext{}); err != nil {
		tester.Fatalf("turn.cancel failed: %v", err)
	}
	if _, err := svc.Dispatch(context.Background(), "antigravity.thread.manage", json.RawMessage(`{"threadId":"conv-new-1","action":"rename","title":"Renamed"}`), CallContext{}); err != nil {
		tester.Fatalf("thread.manage failed: %v", err)
	}
	if _, err := svc.Dispatch(context.Background(), "antigravity.thread.delete", json.RawMessage(`{"threadId":"conv-new-1"}`), CallContext{}); err != nil {
		tester.Fatalf("thread.delete failed: %v", err)
	}
	fix.mu.Lock()
	cancelledID := fix.lastCancelledID
	deletedID := fix.lastDeletedID
	fix.mu.Unlock()
	if cancelledID != "conv-new-1" || deletedID != "conv-new-1" {
		tester.Fatalf("expected cancel & delete calls for conv-new-1, got cancel=%q delete=%q", cancelledID, deletedID)
	}
}

func TestBoundThreadReadDTOEnforces220KiBLimit(tester *testing.T) {
	bigText := strings.Repeat("A", 50<<10)
	turns := make([]ThreadTurnDTO, 0, 20)
	for idx := 0; idx < 20; idx++ {
		turns = append(turns, ThreadTurnDTO{
			ID:     "turn-" + strconv.Itoa(idx+1),
			Index:  idx,
			Status: "completed",
			Items: []ThreadItemDTO{
				{ID: "item-u", Kind: "user_message", Text: bigText},
				{ID: "item-a", Kind: "assistant_message", Text: bigText, Output: bigText},
			},
		})
	}
	bounded := BoundThreadReadDTO(ThreadReadDTO{
		HomeID:           "default",
		Thread:           ThreadSummaryDTO{ID: "huge-thread", Title: "Huge"},
		Turns:            turns,
		TotalTurns:       len(turns),
		PendingApprovals: []PendingApprovalDTO{},
	})
	raw, _ := json.Marshal(bounded)
	if len(raw) > MaxPayloadBytes {
		tester.Fatalf("expected bounded ThreadReadDTO <= %d bytes, got %d", MaxPayloadBytes, len(raw))
	}
}

func TestServiceRejectsTraversalThreadIDs(tester *testing.T) {
	userRoot := tester.TempDir()
	homeDir := seedOfflineFixture(tester, userRoot)
	fix := newMockDaemonFixture(tester, homeDir)
	defer fix.Close()

	env := discovery.EnvSnapshot{HomeDir: userRoot}
	svc := New(Options{
		Env:        &env,
		IncludeWSL: false,
		DaemonProbeOpts: discovery.DaemonProbeOptions{
			CheckPID: func(int) bool { return true },
		},
	})
	defer svc.Close()

	badIDs := []string{"../secret", `..\secret`, "a/b", `a\b`, "..", ".hidden"}
	calls := []struct {
		tool string
		args func(id string) map[string]any
	}{
		{"antigravity.thread.read", func(id string) map[string]any { return map[string]any{"threadId": id} }},
		{"antigravity.turn.poll", func(id string) map[string]any { return map[string]any{"threadId": id, "afterCursor": 0} }},
		{"antigravity.task.status", func(id string) map[string]any { return map[string]any{"threadId": id} }},
		{"antigravity.turn.send", func(id string) map[string]any { return map[string]any{"threadId": id, "prompt": "hi"} }},
		{"antigravity.turn.cancel", func(id string) map[string]any { return map[string]any{"threadId": id} }},
		{"antigravity.approval.respond", func(id string) map[string]any {
			return map[string]any{"threadId": id, "approvalId": "run_command|t|1", "decision": "allow"}
		}},
		{"antigravity.thread.manage", func(id string) map[string]any { return map[string]any{"threadId": id, "action": "pin"} }},
		{"antigravity.thread.delete", func(id string) map[string]any { return map[string]any{"threadId": id} }},
	}
	for _, bad := range badIDs {
		for _, tc := range calls {
			raw, _ := json.Marshal(tc.args(bad))
			if _, err := svc.Dispatch(context.Background(), tc.tool, raw, CallContext{}); err == nil {
				tester.Fatalf("expected %s to reject traversal threadId %q", tc.tool, bad)
			}
		}
	}
}

func TestServiceTurnPollInitialActiveErrorRecoveryAndDaemonEviction(tester *testing.T) {
	userRoot := tester.TempDir()
	homeDir := seedOfflineFixture(tester, userRoot)
	daemonDir := filepath.Join(homeDir, "daemon")
	if err := os.MkdirAll(daemonDir, 0o755); err != nil {
		tester.Fatalf("mkdir daemon: %v", err)
	}

	var streamAttempt atomic.Int32
	releaseFirstFrame := make(chan struct{})
	firstStreamConnected := make(chan struct{}, 1)
	oldStreamCancelled := make(chan struct{}, 2)

	srv1 := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/healthz" {
			writer.WriteHeader(http.StatusOK)
			return
		}
		if req.URL.Path != "/"+daemon.ServiceLanguageServer+"/StreamAgentStateUpdates" {
			http.NotFound(writer, req)
			return
		}
		attempt := streamAttempt.Add(1)
		writer.Header().Set("Content-Type", "application/connect+json")
		switch attempt {
		case 1:
			select {
			case firstStreamConnected <- struct{}{}:
			default:
			}
			// Hold before first frame so initial poll tests pending active state.
			select {
			case <-releaseFirstFrame:
			case <-req.Context().Done():
				return
			}
			frame1 := []byte(`{"update":{"status":"CASCADE_RUN_STATUS_RUNNING","mainTrajectoryUpdate":{"trajectoryId":"traj-1","stepsUpdate":{"steps":[{"type":"CORTEX_STEP_TYPE_PLANNER_RESPONSE","plannerResponse":{"response":"chunk-1"}}]}}}}`)
			_, _ = writer.Write(daemon.EncodeConnectEnvelope(0, frame1))
			_, _ = writer.Write(daemon.EncodeConnectEnvelope(0x02, []byte(`{"error":{"code":"unavailable","message":"stream interrupted"}}`)))
		default:
			frame2 := []byte(`{"update":{"status":"CASCADE_RUN_STATUS_RUNNING","mainTrajectoryUpdate":{"trajectoryId":"traj-1","stepsUpdate":{"steps":[{"type":"CORTEX_STEP_TYPE_PLANNER_RESPONSE","plannerResponse":{"response":"chunk-2"}}]}}}}`)
			_, _ = writer.Write(daemon.EncodeConnectEnvelope(0, frame2))
			if flusher, ok := writer.(http.Flusher); ok {
				flusher.Flush()
			}
			<-req.Context().Done()
			select {
			case oldStreamCancelled <- struct{}{}:
			default:
			}
		}
	}))
	defer srv1.Close()

	writeDescriptor := func(pid int, srv *httptest.Server, token string) {
		parsed, _ := url.Parse(srv.URL)
		port, _ := strconv.Atoi(parsed.Port())
		descRaw, _ := json.Marshal(discovery.DaemonDescriptor{
			PID:       pid,
			HTTPPort:  port,
			LSVersion: "2.41.1",
			CSRFToken: token,
		})
		if err := os.WriteFile(filepath.Join(daemonDir, "hub_live.json"), descRaw, 0o600); err != nil {
			tester.Fatalf("write descriptor: %v", err)
		}
	}
	writeDescriptor(os.Getpid(), srv1, "csrf-1")

	env := discovery.EnvSnapshot{HomeDir: userRoot}
	svc := New(Options{
		Env:        &env,
		IncludeWSL: false,
		DaemonProbeOpts: discovery.DaemonProbeOptions{
			CheckPID: func(int) bool { return true },
		},
	})
	defer svc.Close()

	// (a) Initial poll BEFORE first frame arrives must stay active (running), NOT idle.
	initialRaw, err := svc.Dispatch(context.Background(), "antigravity.turn.poll", json.RawMessage(`{"threadId":"conv-poll-1","afterCursor":0}`), CallContext{})
	if err != nil {
		tester.Fatalf("initial turn.poll failed: %v", err)
	}
	initial := initialRaw.(TurnPollDTO)
	if !initial.Active || initial.RunState != "running" {
		tester.Fatalf("expected initial poll before first frame to be running/active, got %+v", initial)
	}

	select {
	case <-firstStreamConnected:
	case <-time.After(2 * time.Second):
		tester.Fatalf("timed out waiting for first stream connection")
	}
	close(releaseFirstFrame)

	// Wait until stream 1 finishes with error (cursor 2).
	var errPoll TurnPollDTO
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		pollRaw, pollErr := svc.Dispatch(context.Background(), "antigravity.turn.poll", json.RawMessage(`{"threadId":"conv-poll-1","afterCursor":0}`), CallContext{})
		if pollErr != nil {
			tester.Fatalf("turn.poll failed: %v", pollErr)
		}
		errPoll = pollRaw.(TurnPollDTO)
		if errPoll.NeedsRefresh && errPoll.Error != "" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !errPoll.NeedsRefresh || !strings.Contains(errPoll.Error, "stream interrupted") || errPoll.Cursor < 2 {
		tester.Fatalf("expected error poll with NeedsRefresh=true and cursor >= 2, got %+v", errPoll)
	}

	// (b) Subsequent poll restarts stream 2 and continues with strictly monotonic cursor > errPoll.Cursor.
	afterCursor := errPoll.Cursor
	var recovered TurnPollDTO
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		rawArgs, _ := json.Marshal(map[string]any{"threadId": "conv-poll-1", "afterCursor": afterCursor})
		pollRaw, pollErr := svc.Dispatch(context.Background(), "antigravity.turn.poll", rawArgs, CallContext{})
		if pollErr != nil {
			tester.Fatalf("recovery turn.poll failed: %v", pollErr)
		}
		recovered = pollRaw.(TurnPollDTO)
		if len(recovered.Events) > 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if recovered.Cursor <= afterCursor || len(recovered.Events) == 0 || !recovered.Active {
		tester.Fatalf("expected monotonic cursor > %d and active recovered events, got %+v", afterCursor, recovered)
	}

	// (c) Daemon restarts on a new server/port -> eviction must call StopHome and cancel old stream goroutine!
	srv2 := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/healthz" {
			writer.WriteHeader(http.StatusOK)
			return
		}
		writer.Header().Set("Content-Type", "application/connect+json")
		frame := []byte(`{"update":{"status":"CASCADE_RUN_STATUS_IDLE"}}`)
		_, _ = writer.Write(daemon.EncodeConnectEnvelope(0, frame))
		_, _ = writer.Write(daemon.EncodeConnectEnvelope(0x02, []byte(`{}`)))
	}))
	defer srv2.Close()
	writeDescriptor(os.Getpid()+1, srv2, "csrf-2")

	if _, err := svc.Dispatch(context.Background(), "antigravity.overview", json.RawMessage(`{}`), CallContext{}); err != nil {
		tester.Fatalf("overview after daemon restart failed: %v", err)
	}
	select {
	case <-oldStreamCancelled:
	case <-time.After(2 * time.Second):
		tester.Fatalf("expected daemon eviction to stop old home streams via StopHome")
	}
}

func TestServiceApprovalSecurityAndCompletedSteps(tester *testing.T) {
	userRoot := tester.TempDir()
	homeDir := seedOfflineFixture(tester, userRoot)
	fix := newMockDaemonFixture(tester, homeDir)
	defer fix.Close()

	// Historical completed step still carrying requestedInteraction must NOT become a pending approval.
	fix.mu.Lock()
	fix.trajectorySteps["conv-done-history"] = []daemon.TrajectoryStep{
		{
			Type:   "CORTEX_STEP_TYPE_RUN_COMMAND",
			Status: "CORTEX_STEP_STATUS_DONE",
			Metadata: daemon.StepMetadata{
				SourceTrajectoryStepInfo: &daemon.SourceTrajectoryStepInfo{
					TrajectoryID: "traj-done",
					StepIndex:    1,
				},
			},
			RunCommand: &daemon.StepRunCommand{CommandLine: "echo done"},
			RequestedInteraction: map[string]json.RawMessage{
				"runCommand": json.RawMessage(`{"proposedCommandLine":"echo done"}`),
			},
		},
	}
	fix.mu.Unlock()

	// Verify deterministic detectInteractionKind across repeated runs.
	multiStep := daemon.TrajectoryStep{
		Status: "CORTEX_STEP_STATUS_WAITING",
		RequestedInteraction: map[string]json.RawMessage{
			"mcp":        json.RawMessage(`{"toolName":"x"}`),
			"runCommand": json.RawMessage(`{"proposedCommandLine":"ls"}`),
			"permission": json.RawMessage(`{"reason":"read"}`),
		},
	}
	firstKind, _ := detectInteractionKind(multiStep)
	for range 50 {
		gotKind, _ := detectInteractionKind(multiStep)
		if gotKind != firstKind || gotKind != "run_command" {
			tester.Fatalf("expected deterministic run_command kind, got %q vs %q", gotKind, firstKind)
		}
	}

	env := discovery.EnvSnapshot{HomeDir: userRoot}
	svc := New(Options{
		Env:        &env,
		IncludeWSL: false,
		DaemonProbeOpts: discovery.DaemonProbeOptions{
			CheckPID: func(int) bool { return true },
		},
	})
	defer svc.Close()

	doneReadRaw, err := svc.Dispatch(context.Background(), "antigravity.thread.read", json.RawMessage(`{"threadId":"conv-done-history"}`), CallContext{})
	if err != nil {
		tester.Fatalf("thread.read conv-done-history failed: %v", err)
	}
	doneRead := doneReadRaw.(ThreadReadDTO)
	if len(doneRead.PendingApprovals) != 0 {
		tester.Fatalf("completed step with historical requestedInteraction must not yield pending approvals: %+v", doneRead.PendingApprovals)
	}

	// Strict decision validation: "submit" and "bogus" must be rejected on run_command!
	liveReadRaw, _ := svc.Dispatch(context.Background(), "antigravity.thread.read", json.RawMessage(`{"threadId":"conv-live-1"}`), CallContext{})
	runApprovalID := liveReadRaw.(ThreadReadDTO).PendingApprovals[0].ApprovalID
	for _, badDecision := range []string{"submit", "cancel", "allow_workspace", "bogus"} {
		args, _ := json.Marshal(map[string]any{
			"threadId":   "conv-live-1",
			"approvalId": runApprovalID,
			"decision":   badDecision,
		})
		if _, err := svc.Dispatch(context.Background(), "antigravity.approval.respond", args, CallContext{}); err == nil {
			tester.Fatalf("expected run_command approval to reject disallowed decision %q", badDecision)
		}
	}

	// Strict decision validation on ask_question: "allow" and "decline" must be rejected!
	qReadRaw, _ := svc.Dispatch(context.Background(), "antigravity.thread.read", json.RawMessage(`{"threadId":"conv-question"}`), CallContext{})
	qApprovalID := qReadRaw.(ThreadReadDTO).PendingApprovals[0].ApprovalID
	for _, badDecision := range []string{"allow", "decline", "bogus"} {
		args, _ := json.Marshal(map[string]any{
			"threadId":   "conv-question",
			"approvalId": qApprovalID,
			"decision":   badDecision,
		})
		if _, err := svc.Dispatch(context.Background(), "antigravity.approval.respond", args, CallContext{}); err == nil {
			tester.Fatalf("expected ask_question approval to reject disallowed decision %q", badDecision)
		}
	}

	// Forged approvalId must NOT bypass !matched.Supported on conv-browser!
	forgedArgs, _ := json.Marshal(map[string]any{
		"threadId":   "conv-browser",
		"approvalId": "approval|traj-browser|1",
		"decision":   "allow",
	})
	if _, err := svc.Dispatch(context.Background(), "antigravity.approval.respond", forgedArgs, CallContext{}); err == nil {
		tester.Fatalf("expected forged approvalId to be rejected")
	}

	// task.status must clear stale pending approvals when authoritative GetCascadeTrajectorySteps has none.
	fix.mu.Lock()
	fix.trajectorySteps["conv-live-1"] = []daemon.TrajectoryStep{
		{
			Type:   "CORTEX_STEP_TYPE_RUN_COMMAND",
			Status: "CORTEX_STEP_STATUS_DONE",
			RunCommand: &daemon.StepRunCommand{
				CommandLine: "go test ./...",
			},
		},
	}
	fix.mu.Unlock()
	statusRaw, err := svc.Dispatch(context.Background(), "antigravity.task.status", json.RawMessage(`{"threadId":"conv-live-1"}`), CallContext{})
	if err != nil {
		tester.Fatalf("task.status failed: %v", err)
	}
	status := statusRaw.(TaskStatusDTO)
	if status.PendingApprovalCount != 0 || len(status.PendingApprovals) != 0 {
		tester.Fatalf("expected task.status to clear pending approvals when trajectory steps have none, got %+v", status)
	}
}

func TestServiceTimestampSortingAndBoundTurnPollAtomicCursor(tester *testing.T) {
	// Sub-second timestamp must sort newer than whole-second timestamp even though '.' < 'Z' in ASCII.
	if cmp := compareTimestampStrings("2026-12-27T08:59:52.999Z", "2026-12-27T08:59:52Z"); cmp <= 0 {
		tester.Fatalf("expected 08:59:52.999Z > 08:59:52Z, got cmp=%d", cmp)
	}
	target := ThreadSummaryDTO{ID: "c1", UpdatedAt: "2026-12-27T08:59:52Z"}
	mergeLiveConversation(&target, daemon.Conversation{
		ID:    "c1",
		State: daemon.ConversationState{UpdateTime: "2026-12-27T08:59:52.999Z"},
	}, nil)
	if target.UpdatedAt != "2026-12-27T08:59:52.999Z" {
		tester.Fatalf("expected mergeLiveConversation to prefer newer sub-second timestamp, got %q", target.UpdatedAt)
	}

	// BoundTurnPollDTO must drop entire cursor=5 batch atomically rather than splitting it.
	bigText := strings.Repeat("X", 90<<10)
	boundedPoll := BoundTurnPollDTO(TurnPollDTO{
		HomeID:   "default",
		ThreadID: "conv-1",
		Cursor:   5,
		Events: []PollEventDTO{
			{Cursor: 4, Type: "step", Item: &ThreadItemDTO{ID: "i4", Kind: "assistant_message", Text: "small"}},
			{Cursor: 5, Type: "step", Item: &ThreadItemDTO{ID: "i5a", Kind: "assistant_message", Text: bigText}},
			{Cursor: 5, Type: "step", Item: &ThreadItemDTO{ID: "i5b", Kind: "assistant_message", Text: bigText}},
			{Cursor: 5, Type: "step", Item: &ThreadItemDTO{ID: "i5c", Kind: "assistant_message", Text: bigText}},
		},
		PendingApprovals: []PendingApprovalDTO{},
	})
	if boundedPoll.Cursor != 4 || len(boundedPoll.Events) != 1 || boundedPoll.Events[0].Cursor != 4 {
		tester.Fatalf("expected cursor=5 batch dropped atomically leaving cursor=4, got cursor=%d events=%d", boundedPoll.Cursor, len(boundedPoll.Events))
	}
	if boundedPoll.Truncated == nil || !*boundedPoll.Truncated {
		tester.Fatalf("expected Truncated=true when dropping trailing cursor batch")
	}

	// BoundThreadsListDTO must keep giant thread lists under MaxPayloadBytes.
	items := make([]ThreadSummaryDTO, 0, 100)
	hugePreview := strings.Repeat("P", 10<<10)
	for idx := 0; idx < 100; idx++ {
		items = append(items, ThreadSummaryDTO{
			ID:      "thread-" + strconv.Itoa(idx),
			Title:   hugePreview,
			Preview: hugePreview,
		})
	}
	boundedList := BoundThreadsListDTO(ThreadsListDTO{
		HomeID: "default",
		Items:  items,
		Total:  len(items),
	}, 0)
	raw, _ := json.Marshal(boundedList)
	if len(raw) > MaxPayloadBytes {
		tester.Fatalf("expected BoundThreadsListDTO <= %d bytes, got %d", MaxPayloadBytes, len(raw))
	}
}

func TestServiceHomeDiscoveryCacheAndOverviewBypass(tester *testing.T) {
	userRoot := tester.TempDir()
	seedOfflineFixture(tester, userRoot)
	env := discovery.EnvSnapshot{HomeDir: userRoot}
	svc := New(Options{
		Env:           &env,
		IncludeWSL:    false,
		HomesCacheTTL: 30 * time.Second,
	})
	defer svc.Close()

	// Prime cache via resolveHome.
	homes1, _ := svc.discoverHomes(context.Background(), false)
	if len(homes1) != 1 {
		tester.Fatalf("expected 1 initial home, got %+v", homes1)
	}

	// Add an IDE home directory on disk after cache is populated.
	ideDir := filepath.Join(userRoot, ".gemini", "antigravity-ide")
	if err := os.MkdirAll(ideDir, 0o755); err != nil {
		tester.Fatalf("mkdir ide home: %v", err)
	}

	// Cached lookup within TTL returns cached snapshot (1 home).
	homesCached, _ := svc.discoverHomes(context.Background(), false)
	if len(homesCached) != 1 {
		tester.Fatalf("expected cached home discovery within TTL to return 1 home, got %+v", homesCached)
	}

	// Overview bypasses cache and discovers the newly created IDE home (2 homes).
	overviewRaw, err := svc.Dispatch(context.Background(), "antigravity.overview", json.RawMessage(`{}`), CallContext{})
	if err != nil {
		tester.Fatalf("overview failed: %v", err)
	}
	overview := overviewRaw.(OverviewDTO)
	if len(overview.Homes) != 2 {
		tester.Fatalf("expected overview to bypass cache and discover 2 homes, got %+v", overview.Homes)
	}
}
