package mcp

import (
	"context"
	"encoding/json"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// textResult is the single compact-JSON TextContent result.
func textResult(s string, isErr bool) *sdk.CallToolResult {
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: s}}, IsError: isErr}
}

// handler wraps t for one session: rate limit, guard, `fields`, timeout, error
// mapping, byte cap and logging happen here and nowhere else.
func (e *Env) handler(t *Tool, p Principal, n Narrowing) sdk.ToolHandler {
	return func(ctx context.Context, req *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
		start := e.Now()
		rid := domain.NewID()
		out, bytes, err := e.invoke(ctx, t, p, n, req.Params.Arguments, rid)
		status := "ok"
		var res *sdk.CallToolResult
		switch err := err.(type) {
		case nil:
			res = textResult(out, false)
		case *protoError:
			status = "invalid_arguments"
			e.logCall(rid, p, t, status, start, 0)
			return nil, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: err.msg}
		case *toolError:
			status = err.Rule
			res = textResult(err.text(), true)
		case *replayedError:
			status = "replayed_error"
			res = textResult(err.body, true)
		default:
			status = "internal"
			res = textResult((&toolError{Rule: "internal", Message: "internal error", Hint: "retry or report request id " + rid}).text(), true)
		}
		e.logCall(rid, p, t, status, start, bytes)
		return res, nil
	}
}

func (e *Env) logCall(rid string, p Principal, t *Tool, status string, start time.Time, bytes int) {
	// Argument values and bodies are never logged (D12).
	e.Log.Info("mcp call", "request_id", rid, "principal", p.User.Username, "tool", t.Name, "status", status, "duration", e.Now().Sub(start), "bytes", bytes)
}

func (e *Env) invoke(ctx context.Context, t *Tool, p Principal, n Narrowing, args json.RawMessage, rid string) (string, int, error) {
	if ok, retry := e.limiter.allow(p.Token.ID); !ok {
		return "", 0, rateLimited(retry)
	}
	fields, rest, err := splitFields(args, t)
	if err != nil {
		return "", 0, err
	}
	timeout, _ := time.ParseDuration(e.Cfg.CallTimeout)
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	c := &Call{Env: e, P: p, N: n, Fields: fields, Tool: t, Raw: rest}
	if !t.ReadOnly {
		if err := e.Guard.Before(ctx, p, t.Name, "", rest); err != nil {
			return "", 0, mapError(err, rid)
		}
	}
	idem := e.beginIdem(ctx, t, p, rest)
	if idem.err != nil {
		return "", 0, idem.err
	}
	if idem.replay != "" {
		return idem.replay, len(idem.replay), idem.replayErr
	}
	res, err := t.Run(ctx, c)
	if err != nil {
		err = mapError(err, rid)
		idem.finish(ctx, err, "")
		return "", 0, err
	}
	out, err := render(res, fields, e.Cfg.MaxOutputBytes)
	if err != nil {
		err = mapError(err, rid)
		idem.finish(ctx, err, "")
		return "", 0, err
	}
	idem.finish(ctx, nil, out)
	return out, len(out), nil
}

// splitFields pulls `fields` out of the arguments and validates it.
func splitFields(args json.RawMessage, t *Tool) ([]string, json.RawMessage, error) {
	if t.View == nil || len(args) == 0 {
		return nil, args, nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(args, &m); err != nil {
		return nil, nil, invalidArg("arguments must be a JSON object")
	}
	raw, ok := m["fields"]
	if !ok {
		return nil, args, nil
	}
	var fields []string
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, nil, invalidArg("fields must be an array of strings")
	}
	if err := CheckFields(fields, t.View); err != nil {
		return nil, nil, err
	}
	delete(m, "fields")
	rest, _ := json.Marshal(m)
	return fields, rest, nil
}
