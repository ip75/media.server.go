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
	"time"

	"github.com/qdrant/go-client/qdrant"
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
	cfg    Config
	http   *http.Client
	qdrant *qdrant.Client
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
	if c.qdrant != nil {
		return c.qdrant, nil
	}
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
		return nil, err
	}
	c.qdrant = client
	return c.qdrant, nil
}

func (c *Client) Embed(ctx context.Context, inputs []string) ([][]float32, error) {
	body := map[string]any{"input": inputs}
	if c.cfg.EmbeddingsModel != "" {
		body["model"] = c.cfg.EmbeddingsModel
	}
	var resp struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPost, strings.TrimRight(c.cfg.EmbeddingsURL, "/")+"/embeddings", body, &resp); err != nil {
		return nil, err
	}
	out := make([][]float32, 0, len(resp.Data))
	for _, d := range resp.Data {
		out = append(out, d.Embedding)
	}
	if len(out) != len(inputs) {
		return nil, fmt.Errorf("embeddings count mismatch: got %d want %d", len(out), len(inputs))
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

	const batchSize = 16
	indexed := 0
	skipped := 0
	for i := 0; i < len(items); i++ {
		item := items[i]

		exists, err := c.mediaIndexed(ctx, item.ID)
		if err != nil {
			slog.Warn("semantic index existence check failed, will index", "media_id", item.ID, "error", err)
		} else if exists {
			skipped++
			continue
		}

		chunks := SplitText(item.Text, DefaultChunkOptions())
		if len(chunks) == 0 {
			continue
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
					Id:      qdrant.NewIDNum(item.ID*100000 + uint64(chunkIndex)),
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

func (c *Client) mediaIndexed(ctx context.Context, mediaID uint64) (bool, error) {
	qc, err := c.qdrantClient()
	if err != nil {
		return false, err
	}
	count, err := qc.Count(ctx, &qdrant.CountPoints{
		CollectionName: c.cfg.QdrantCollection,
		Exact:          qdrant.PtrOf(true),
		Filter: &qdrant.Filter{
			Must: []*qdrant.Condition{qdrant.NewMatchInt("media_id", int64(mediaID))},
		},
	})
	if err != nil {
		// Collection may not exist yet.
		if strings.Contains(err.Error(), "Not found") || strings.Contains(err.Error(), "doesn't exist") {
			return false, nil
		}
		return false, err
	}
	return count > 0, nil
}
