package context

import (
	"context"
	"net/http"

	"github.com/silenceper/wechat/v2/credential"
	"github.com/silenceper/wechat/v2/officialaccount/config"
	"github.com/silenceper/wechat/v2/util"
)

// Context struct
type Context struct {
	*config.Config
	credential.AccessTokenHandle
	HTTPClient *http.Client
}

func (ctx *Context) HTTPGet(uri string) ([]byte, error) {
	return util.HTTPGetContext(ctx.ToContext(), uri)
}

func (ctx *Context) HTTPPost(uri string, data string) ([]byte, error) {
	return util.HTTPPostContext(ctx.ToContext(), uri, []byte(data), nil)
}

func (ctx *Context) PostJSON(uri string, obj interface{}) ([]byte, error) {
	return util.PostJSONContext(ctx.ToContext(), uri, obj)
}

func (ctx *Context) ToContext() context.Context {
	c := context.Background()
	if ctx.HTTPClient != nil {
		return util.WithHTTPClient(c, ctx.HTTPClient)
	}
	return c
}

func (ctx *Context) WithContext(c context.Context) context.Context {
	if ctx.HTTPClient != nil {
		return util.WithHTTPClient(c, ctx.HTTPClient)
	}
	return c
}

func (ctx *Context) GetAccessToken() (string, error) {
	if ctx.HTTPClient != nil {
		if ctxHandle, ok := ctx.AccessTokenHandle.(credential.AccessTokenContextHandle); ok {
			return ctxHandle.GetAccessTokenContext(ctx.ToContext())
		}
	}
	return ctx.AccessTokenHandle.GetAccessToken()
}
