// Author: Renatus Bernardo, Wolinet AI
package wolinet

import (
	"net/http"
	"os"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func resolveKeys(r *web.Request) (langoKey, wolinexKey string) {
	if p, err := model.Query[models.AiProvider]().Where("type", "=", models.TypeWolinet).OrderByDesc("is_default").First(r); err == nil {
		langoKey = p.APIKey()
	}
	if langoKey == "" {
		langoKey = os.Getenv("WOLINET_API_KEY")
	}
	wolinexKey = os.Getenv("WOLINEX_API_KEY")
	if wolinexKey == "" {
		wolinexKey = langoKey
	}
	return langoKey, wolinexKey
}

func Health(r *web.Request) *web.Response {
	ok, err := services.From(r).Lango.Health(r)
	if err != nil {
		return web.JSON(map[string]any{"online": false, "error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(map[string]any{"online": ok, "base_url": "https://lango.wolinet.com/v1"})
}

func Models(r *web.Request) *web.Response {
	key, _ := resolveKeys(r)
	list, err := services.From(r).Lango.Models(r, key)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error(), "models": models.DefaultModels[models.TypeWolinet]}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(map[string]any{"models": list})
}

func Chat(r *web.Request) *web.Response {
	key, _ := resolveKeys(r)
	payload, err := r.Bind[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	out, err := services.From(r).Lango.ChatCompletion(r, key, payload)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func Embeddings(r *web.Request) *web.Response {
	key, _ := resolveKeys(r)
	in, err := r.Bind[struct {
		Model string `json:"model"`
		Input any    `json:"input"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	out, err := services.From(r).Lango.Embeddings(r, key, in.Model, in.Input)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func Rerank(r *web.Request) *web.Response {
	key, _ := resolveKeys(r)
	in, err := r.Bind[struct {
		Model     string   `json:"model"`
		Query     string   `json:"query"`
		Documents []string `json:"documents"`
		TopN      int      `json:"top_n"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	out, err := services.From(r).Lango.Rerank(r, key, in.Model, in.Query, in.Documents, in.TopN)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func Images(r *web.Request) *web.Response {
	key, _ := resolveKeys(r)
	in, err := r.Bind[struct {
		Model  string `json:"model"`
		Prompt string `json:"prompt"`
		Size   string `json:"size"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	out, err := services.From(r).Lango.GenerateImage(r, key, in.Model, in.Prompt, in.Size)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func Speech(r *web.Request) *web.Response {
	key, _ := resolveKeys(r)
	in, err := r.Bind[struct {
		Model string `json:"model"`
		Voice string `json:"voice"`
		Input string `json:"input"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	raw, ct, err := services.From(r).Lango.TextToSpeech(r, key, in.Model, in.Voice, in.Input)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return &web.Response{
		Status: http.StatusOK,
		Header: http.Header{"Content-Type": {ct}},
		Body:   raw,
	}
}

func BrowserSearch(r *web.Request) *web.Response {
	key, _ := resolveKeys(r)
	in, err := r.Bind[struct {
		Query string `json:"query"`
		Limit int    `json:"limit"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	out, err := services.From(r).Lango.BrowserSearch(r, key, in.Query, in.Limit)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func BrowserFetch(r *web.Request) *web.Response {
	key, _ := resolveKeys(r)
	in, err := r.Bind[struct {
		URL    string `json:"url"`
		Format string `json:"format"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	out, err := services.From(r).Lango.BrowserFetch(r, key, in.URL, in.Format)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func BrowserScreenshot(r *web.Request) *web.Response {
	key, _ := resolveKeys(r)
	in, err := r.Bind[struct {
		URL      string `json:"url"`
		FullPage bool   `json:"full_page"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	out, err := services.From(r).Lango.BrowserScreenshot(r, key, in.URL, in.FullPage)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func GenerateKey(r *web.Request) *web.Response {
	key, _ := resolveKeys(r)
	payload, err := r.Bind[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	out, err := services.From(r).Lango.GenerateKey(r, key, payload)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func UpdateKey(r *web.Request) *web.Response {
	key, _ := resolveKeys(r)
	payload, err := r.Bind[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	out, err := services.From(r).Lango.UpdateKey(r, key, payload)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func DeleteKey(r *web.Request) *web.Response {
	key, _ := resolveKeys(r)
	in, err := r.Bind[struct {
		Keys []string `json:"keys"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	out, err := services.From(r).Lango.DeleteKey(r, key, in.Keys)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func DailyActivity(r *web.Request) *web.Response {
	key, _ := resolveKeys(r)
	start := r.URL.Query().Get("start_date")
	end := r.URL.Query().Get("end_date")
	if start == "" {
		start = time.Now().UTC().AddDate(0, 0, -30).Format("2006-01-02")
	}
	if end == "" {
		end = time.Now().UTC().Format("2006-01-02")
	}
	out, err := services.From(r).Lango.DailyActivity(r, key, start, end)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func SpendLogs(r *web.Request) *web.Response {
	key, _ := resolveKeys(r)
	out, err := services.From(r).Lango.SpendLogs(r, key, r.URL.Query().Get("start_date"), r.URL.Query().Get("end_date"))
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

// Wolinex Skills, MCP, RAG/Vectors, Memories & Automations
func ListSkills(r *web.Request) *web.Response {
	_, tok := resolveKeys(r)
	out, err := services.From(r).Wolinex.ListSkills(r, tok)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func GetSkill(r *web.Request) *web.Response {
	_, tok := resolveKeys(r)
	out, err := services.From(r).Wolinex.GetSkill(r, tok, r.PathValue("id"))
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func MCPStatus(r *web.Request) *web.Response {
	_, tok := resolveKeys(r)
	out, err := services.From(r).Wolinex.MCPStatus(r, tok)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func MCPSovereign(r *web.Request) *web.Response {
	_, tok := resolveKeys(r)
	payload, err := r.Bind[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	out, err := services.From(r).Wolinex.MCPSovereign(r, tok, payload)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func ListKnowledge(r *web.Request) *web.Response {
	_, tok := resolveKeys(r)
	out, err := services.From(r).Wolinex.ListKnowledge(r, tok)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func RAGIngest(r *web.Request) *web.Response {
	_, tok := resolveKeys(r)
	in, err := r.Bind[struct {
		Name       string `json:"name"`
		Content    string `json:"content"`
		URL        string `json:"url"`
		Collection string `json:"collection_name"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	var out any
	if in.URL != "" {
		out, err = services.From(r).Wolinex.ProcessURL(r, tok, in.URL, in.Collection)
	} else {
		out, err = services.From(r).Wolinex.ProcessText(r, tok, in.Name, in.Content, in.Collection)
	}
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func RAGQuery(r *web.Request) *web.Response {
	_, tok := resolveKeys(r)
	in, err := r.Bind[struct {
		CollectionNames []string `json:"collection_names"`
		Query           string   `json:"query"`
		K               int      `json:"k"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	out, err := services.From(r).Wolinex.QueryCollection(r, tok, in.CollectionNames, in.Query, in.K)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func MemoriesList(r *web.Request) *web.Response {
	_, tok := resolveKeys(r)
	out, err := services.From(r).Wolinex.ListMemories(r, tok)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func MemoriesAdd(r *web.Request) *web.Response {
	_, tok := resolveKeys(r)
	in, err := r.Bind[struct {
		Content string `json:"content"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	out, err := services.From(r).Wolinex.AddMemory(r, tok, in.Content)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func MemoriesQuery(r *web.Request) *web.Response {
	_, tok := resolveKeys(r)
	in, err := r.Bind[struct {
		Content string `json:"content"`
		K       int    `json:"k"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	out, err := services.From(r).Wolinex.QueryMemory(r, tok, in.Content, in.K)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func ListAutomations(r *web.Request) *web.Response {
	_, tok := resolveKeys(r)
	out, err := services.From(r).Wolinex.ListAutomations(r, tok)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}

func RunAutomation(r *web.Request) *web.Response {
	_, tok := resolveKeys(r)
	payload, _ := r.Bind[map[string]any]()
	out, err := services.From(r).Wolinex.RunAutomation(r, tok, r.PathValue("id"), payload)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(out)
}
