package gateway

import (
	"context"
	"net/http"

	searcherv1 "github.com/ta-ku44/search-engine/gen/search_engine/searcher/v1"
	"github.com/ta-ku44/search-engine/gen/search_engine/searcher/v1/searcherv1connect"

	"github.com/danielgtaylor/huma/v2"
)

type SearchParams struct {
	Query string `query:"q" required:"true" doc:"Search query"`
}

type SearchResponse struct {
	Body struct {
		Hits []Hit `json:"hits" doc:"List of search results"`
	}
}

type Hit struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

type Deps struct {
	Searcher searcherv1connect.SearcherServiceClient
}

func AddRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "search-pages",
		Method:      http.MethodGet,
		Path:        "/search",
		Summary:     "Search pages",
		Description: "Search crawled pages by keyword and return matching results.",
	}, func(ctx context.Context, input *SearchParams) (*SearchResponse, error) {
		res, err := deps.Searcher.Search(ctx, &searcherv1.SearchRequest{Query: input.Query, Limit: 20})
		if err != nil {
			return nil, huma.Error502BadGateway("searcher request failed", err)
		}

		out := &SearchResponse{}
		out.Body.Hits = make([]Hit, 0, len(res.GetHits()))
		for _, hit := range res.GetHits() {
			out.Body.Hits = append(out.Body.Hits, Hit{URL: hit.GetUrl(), Title: hit.GetTitle()})
		}
		return out, nil
	})
}
