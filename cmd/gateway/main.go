package main

import (
	"fmt"
	"net/http"

	"github.com/ta-ku44/search-engine/gen/search_engine/searcher/v1/searcherv1connect"
	"github.com/ta-ku44/search-engine/internal/gateway"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/danielgtaylor/huma/v2/humacli"
	"github.com/go-chi/chi/v5"

	_ "github.com/danielgtaylor/huma/v2/formats/cbor"
)

type Options struct {
	Port int `doc:"Port to listen on" short:"p" default:"8888"`
}

func main() {
	client := searcherv1connect.NewSearcherServiceClient(
		connect.NewClient(
			connecthttp.NewTransport(
				http.DefaultClient,
				"http://localhost:8083",
				connecthttp.WithGRPC(),
			),
		),
	)

	cli := humacli.New(func(hooks humacli.Hooks, options *Options) {
		router := chi.NewMux()
		config := huma.DefaultConfig("Search Gateway API", "1.0.0")
		config.DocsRenderer = huma.DocsRendererScalar
		api := humachi.New(router, config)

		gateway.AddRoutes(api, gateway.Deps{Searcher: client})

		hooks.OnStart(func() {
			fmt.Printf("Starting gateway on port %d...\n", options.Port)
			http.ListenAndServe(fmt.Sprintf(":%d", options.Port), router)
		})
	})

	cli.Run()
}
