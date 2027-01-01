package semantic

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/qdrant/go-client/qdrant"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Config struct {
	QdrantHost       string
	QdrantPort       int
	QdrantCollection string
	QdrantAPIKey     string
	QdrantUseTLS     bool
	EmbeddingsURL    string
	EmbeddingsModel  string
	QueryInstruction string
	Timeout          time.Duration
	SearchTimeout    time.Duration
	ScoreThreshold   float32
}

const defaultQueryInstruction = "Instruct: Given a voice search query, retrieve relevant lecture transcript passages that answer the query\nQuery:"

type Client struct {
	cfg         Config
	http        *http.Client
	qdrantOnce  sync.Once
	qdrant      *qdrant.Client
	qdrantErr   error
}

type SearchHit struct {
	MediaID    uint64
	Score      float32
	StartSec   uint32
	EndSec     uint32
	ChunkIndex uint32
}

type MediaText struct {
	ID    uint64
	Title string
	Year  int
	Text  string
}

func New(cfg Config) *Client {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 30 * time.Second
	}
	if cfg.SearchTimeout <= 0 {
		cfg.SearchTimeout = 10 * time.Second
	}
	if cfg.QdrantCollection == "" {
		cfg.QdrantCollection = "media_transcripts"
	}
	if cfg.QueryInstruction == "" {
		cfg.QueryInstruction = defaultQueryInstruction
	}
	return &Client{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout}}
}

func (c *Client) Enabled() bool {
	return c.cfg.QdrantHost != "" && c.cfg.EmbeddingsURL != ""
}

func (c *Client) SearchTimeout() time.Duration {
	return c.cfg.SearchTimeout
}

func (c *Client) qdrantClient() (*qdrant.Client, error) {
	c.qdrantOnce.Do(func() {
		port := c.cfg.QdrantPort
		if port == 0 {
			port = 6334
		}
		host := c.cfg.QdrantHost
		if host == "" {
			host = "localhost"
		}
		client, err := qdrant.NewClient(&qdrant.Config{
			Host:                   host,
			Port:                   port,
			APIKey:                 c.cfg.QdrantAPIKey,
			UseTLS:                 c.cfg.QdrantUseTLS,
			SkipCompatibilityCheck: true,
		})
		if err != nil {
			c.qdrantErr = err
			return
		}
		c.qdrant = client
	})
	if c.qdrantErr != nil {
		return nil, c.qdrantErr
	}
	return c.qdrant, nil
}

func (c *Client) Embed(ctx context.Context, inputs []string) ([][]float32, error) {
	body := map[string]any{"input": inputs}
	if c.cfg.EmbeddingsModel != "" {
		body["model"] = c.cfg.EmbeddingsModel
	}
	var resp struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPost, strings.TrimRight(c.cfg.EmbeddingsURL, "/")+"/embeddings", body, &resp); err != nil {
		return nil, err
	}
	if len(resp.Data) != len(inputs) {
		return nil, fmt.Errorf("embeddings count mismatch: got %d want %d", len(resp.Data), len(inputs))
	}
	out := make([][]float32, len(inputs))
	hasNonZeroIndex := false
	for _, d := range resp.Data {
		if d.Index != 0 {
			hasNonZeroIndex = true
			break
		}
	}
	if !hasNonZeroIndex && len(resp.Data) > 1 {
		// Server omitted index field; assume response order matches input.
		for i, d := range resp.Data {
			out[i] = d.Embedding
		}
		return out, nil
	}
	seen := make([]bool, len(inputs))
	for _, d := range resp.Data {
		if d.Index < 0 || d.Index >= len(inputs) {
			return nil, fmt.Errorf("embedding index out of range: %d", d.Index)
		}
		if seen[d.Index] {
			return nil, fmt.Errorf("duplicate embedding index: %d", d.Index)
		}
		out[d.Index] = d.Embedding
		seen[d.Index] = true
	}
	return out, nil
}

func (c *Client) EnsureCollection(ctx context.Context, vectorSize uint64) error {
	qc, err := c.qdrantClient()
	if err != nil {
		return err
	}
	exists, err := qc.CollectionExists(ctx, c.cfg.QdrantCollection)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	return qc.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: c.cfg.QdrantCollection,
		VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
			Size:     vectorSize,
			Distance: qdrant.Distance_Cosine,
		}),
	})
}

func (c *Client) DeleteCollection(ctx context.Context) error {
	qc, err := c.qdrantClient()
	if err != nil {
		return err
	}
	exists, err := qc.CollectionExists(ctx, c.cfg.QdrantCollection)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	return qc.DeleteCollection(ctx, c.cfg.QdrantCollection)
}

func (c *Client) Count(ctx context.Context) (uint64, error) {
	qc, err := c.qdrantClient()
	if err != nil {
		return 0, err
	}
	return qc.Count(ctx, &qdrant.CountPoints{CollectionName: c.cfg.QdrantCollection, Exact: new(true)})
}

func (c *Client) Upsert(ctx context.Context, points []*qdrant.PointStruct) error {
	if len(points) == 0 {
		return nil
	}
	qc, err := c.qdrantClient()
	if err != nil {
		return err
	}
	_, err = qc.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: c.cfg.QdrantCollection,
		Wait:           new(true),
		Points:         points,
	})
	return err
}

func (c *Client) Search(ctx context.Context, vector []float32, limit uint64) ([]SearchHit, error) {
	qc, err := c.qdrantClient()
	if err != nil {
		return nil, err
	}
	req := &qdrant.QueryPoints{
		CollectionName: c.cfg.QdrantCollection,
		Query:          qdrant.NewQueryDense(vector),
		Limit:          qdrant.PtrOf(limit),
		WithPayload:    qdrant.NewWithPayloadInclude("media_id", "start_sec", "end_sec", "chunk_index"),
	}
	if c.cfg.ScoreThreshold > 0 {
		req.ScoreThreshold = &c.cfg.ScoreThreshold
	}
	result, err := qc.Query(ctx, req)
	if err != nil {
		return nil, err
	}
	hits := make([]SearchHit, 0, len(result))
	for _, p := range result {
		hit := SearchHit{Score: p.Score}
		if v, ok := p.Payload["media_id"]; ok {
			hit.MediaID = uint64(v.GetIntegerValue())
		}
		if v, ok := p.Payload["start_sec"]; ok {
			hit.StartSec = uint32(v.GetIntegerValue())
		}
		if v, ok := p.Payload["end_sec"]; ok {
			hit.EndSec = uint32(v.GetIntegerValue())
		}
		if v, ok := p.Payload["chunk_index"]; ok {
			hit.ChunkIndex = uint32(v.GetIntegerValue())
		}
		if hit.MediaID != 0 {
			hits = append(hits, hit)
		}
	}
	return hits, nil
}

func (c *Client) doJSON(ctx context.Context, method, url string, body any, out any) error {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, r)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return fmt.Errorf("%s %s: status %d: %s", method, url, res.StatusCode, strings.TrimSpace(string(b)))
	}
	if out == nil {
		io.Copy(io.Discard, res.Body)
		return nil
	}
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}



func (c *Client) SearchText(ctx context.Context, query string, limit uint32) ([]SearchHit, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	vectors, err := c.Embed(ctx, []string{c.cfg.QueryInstruction + query})
	if err != nil {
		return nil, err
	}
	if len(vectors) == 0 {
		return nil, fmt.Errorf("empty embedding")
	}
	return c.Search(ctx, vectors[0], uint64(limit))
}

func (c *Client) IndexMediaTexts(ctx context.Context, items []MediaText) error {
	if !c.Enabled() || len(items) == 0 {
		return nil
	}
	slog.Info("semantic indexing started", "items", len(items))

	const (
		batchSize    = 16
		maxChunkSlots = 100000
	)
	indexed := 0
	skipped := 0
	for i := 0; i < len(items); i++ {
		item := items[i]
		chunks := SplitText(item.Text, DefaultChunkOptions())
		if len(chunks) == 0 {
			continue
		}
		if len(chunks) >= maxChunkSlots {
			return fmt.Errorf("media_id=%d has too many chunks (%d)", item.ID, len(chunks))
		}

		existing, err := c.mediaPointCount(ctx, item.ID)
		if err != nil {
			return fmt.Errorf("count indexed points media_id=%d: %w", item.ID, err)
		}
		if existing == uint64(len(chunks)) {
			skipped++
			if (indexed+skipped)%50 == 0 {
				slog.Info("semantic indexing progress", "processed", indexed+skipped, "indexed", indexed, "skipped", skipped, "total", len(items))
			}
			continue
		}
		if existing > 0 {
			// Partial or stale index (text/chunking changed): reindex item cleanly.
			if err := c.DeleteMediaPoints(ctx, item.ID); err != nil {
				return fmt.Errorf("delete stale points media_id=%d: %w", item.ID, err)
			}
		}

		for start := 0; start < len(chunks); start += batchSize {
			end := start + batchSize
			if end > len(chunks) {
				end = len(chunks)
			}
			batch := chunks[start:end]
			vectors, err := c.Embed(ctx, batch)
			if err != nil {
				return fmt.Errorf("embed media_id=%d: %w", item.ID, err)
			}
			if len(vectors) == 0 {
				continue
			}
			if err := c.EnsureCollection(ctx, uint64(len(vectors[0]))); err != nil {
				return fmt.Errorf("ensure qdrant collection: %w", err)
			}
			points := make([]*qdrant.PointStruct, 0, len(vectors))
			for j, vec := range vectors {
				chunkIndex := uint32(start + j)
				points = append(points, &qdrant.PointStruct{
					Id:      qdrant.NewIDNum(item.ID*uint64(maxChunkSlots) + uint64(chunkIndex)),
					Vectors: qdrant.NewVectorsDense(vec),
					Payload: qdrant.NewValueMap(map[string]any{
						"media_id":    item.ID,
						"title":       item.Title,
						"year":        item.Year,
						"chunk_index": chunkIndex,
						"start_sec":   0,
						"end_sec":     0,
						"text":        batch[j],
					}),
				})
			}
			if err := c.Upsert(ctx, points); err != nil {
				return fmt.Errorf("upsert media_id=%d: %w", item.ID, err)
			}
		}
		indexed++
		if (indexed+skipped)%50 == 0 {
			slog.Info("semantic indexing progress", "processed", indexed+skipped, "indexed", indexed, "skipped", skipped, "total", len(items))
		}
	}
	slog.Info("semantic indexing finished", "indexed", indexed, "skipped", skipped, "total", len(items))
	return nil
}

func (c *Client) DeleteMediaPoints(ctx context.Context, mediaID uint64) error {
	qc, err := c.qdrantClient()
	if err != nil {
		return err
	}
	_, err = qc.Delete(ctx, &qdrant.DeletePoints{
		CollectionName: c.cfg.QdrantCollection,
		Wait:           new(true),
		Points: &qdrant.PointsSelector{
			PointsSelectorOneOf: &qdrant.PointsSelector_Filter{
				Filter: &qdrant.Filter{
					Must: []*qdrant.Condition{qdrant.NewMatchInt("media_id", int64(mediaID))},
				},
			},
		},
	})
	if isNotFound(err) {
		return nil
	}
	return err
}

func (c *Client) mediaPointCount(ctx context.Context, mediaID uint64) (uint64, error) {
	qc, err := c.qdrantClient()
	if err != nil {
		return 0, err
	}
	count, err := qc.Count(ctx, &qdrant.CountPoints{
		CollectionName: c.cfg.QdrantCollection,
		Exact:          new(true),
		Filter: &qdrant.Filter{
			Must: []*qdrant.Condition{qdrant.NewMatchInt("media_id", int64(mediaID))},
		},
	})
	if err != nil {
		if isNotFound(err) {
			return 0, nil
		}
		return 0, err
	}
	return count, nil
}

func isNotFound(err error) bool {
	if err == nil {
		return false
	}
	if status.Code(err) == codes.NotFound {
		return true
	}
	// Fallback for clients that don't preserve gRPC status codes.
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "not found") || strings.Contains(msg, "doesn't exist")
}
