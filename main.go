// Binary `vantaloom-plugin-llm-openai` is an independent, hot-replaceable LLM protocol plugin
// providing `llm.dialect.openai-v1`, `llm.dialect.openai-chat`, and `llm.dialect.openai-responses`.
package main

import (
	"net/http"

	"vantaloom.dev/plugins/llm-openai/service"
	"vantaloom.dev/proto/gen/vantaloom/plugins/model_gateway/v1/model_gatewayv1connect"
	"vantaloom.dev/sdk/go/plugin"
	"vantaloom.dev/sdk/go/transport"
)

func main() {
	plugin.Run("builtin.llm-openai", func(_ plugin.RuntimeEnv, scope *plugin.Scope, mux *http.ServeMux) error {
		svc := service.NewHandler(nil)
		scope.OnDispose(func() {
			svc.Close()
		})
		path, h := model_gatewayv1connect.NewLlmDialectServiceHandler(svc, transport.DefaultHandlerOptions()...)
		mux.Handle(path, h)
		return nil
	})
}
