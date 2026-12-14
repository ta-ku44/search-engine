package main

import (
	"context"
	"net/http"

	searcherv1 "github.com/ta-ku44/search-engine/gen/search_engine/searcher/v1"
	"github.com/ta-ku44/search-engine/gen/search_engine/searcher/v1/searcherv1connect"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
)

type searcherServer struct {
	searcherv1connect.UnimplementedSearcherServiceHandler
}

func (s *searcherServer) Search(ctx context.Context, req *searcherv1.SearchRequest) (*searcherv1.SearchResponse, error) {
	// TODO: 索引を引いて結果を返す。
	return &searcherv1.SearchResponse{
		Hits: []*searcherv1.Hit{
			{Url: "https://example.com/", Title: "Example Domain"},
		},
	}, nil
}

func main() {
	server := connect.NewServer()
	searcherv1connect.RegisterSearcherServiceHandler(server, &searcherServer{})
	mux := http.NewServeMux()
	connecthttp.Mount(mux, server)
	p := new(http.Protocols)
	p.SetHTTP1(true)
	p.SetUnencryptedHTTP2(true)
	s := http.Server{
		Addr:      ":8083",
		Handler:   mux,
		Protocols: p,
	}
	s.ListenAndServe()
}
