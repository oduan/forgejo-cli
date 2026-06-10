package httpclient

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
)

type Doer interface {
	Do(*http.Request) (*http.Response, error)
}

type Client struct {
	Doer Doer
}

type Request struct {
	Method      string
	URL         string
	AccessToken string
	Body        []byte
	BodySet     bool
}

type Response struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

func (c Client) Do(ctx context.Context, req Request) (Response, error) {
	var body io.Reader
	if req.BodySet {
		body = bytes.NewReader(req.Body)
	}

	httpReq, err := http.NewRequestWithContext(ctx, req.Method, req.URL, body)
	if err != nil {
		return Response{}, err
	}
	if req.AccessToken != "" {
		httpReq.Header.Set("Authorization", "token "+req.AccessToken)
	}
	if req.BodySet {
		httpReq.Header.Set("Content-Type", "application/json")
	}

	doer := c.Doer
	if doer == nil {
		doer = http.DefaultClient
	}

	httpResp, err := doer.Do(httpReq)
	if err != nil {
		if httpResp != nil && httpResp.Body != nil {
			_ = httpResp.Body.Close()
		}
		return Response{}, err
	}
	if httpResp.Body == nil {
		return Response{}, errors.New("response body is nil")
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return Response{}, err
	}

	return Response{
		StatusCode: httpResp.StatusCode,
		Header:     httpResp.Header.Clone(),
		Body:       respBody,
	}, nil
}
