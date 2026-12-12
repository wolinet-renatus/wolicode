// Author: Renatus Bernardo, Wolinet AI
package files

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func FileManagerIndex(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	projects, _ := model.Query[models.Project]().Where("user_id", "=", user.ID).WhereNull("deleted_at").Get(r)
	if projects == nil {
		projects = []models.Project{}
	}
	var totalBytes int64
	for _, p := range projects {
		totalBytes += p.StorageUsedBytes
	}
	enabled := user.IsAdmin()
	unlimited := user.IsAdmin()
	var maxFileSizeMB int64 = 50
	var limitMB any = nil
	if !user.IsAdmin() {
		if plan, err := user.CurrentPlan(r); err == nil && plan != nil {
			enabled = plan.EnableFileStorage
			if plan.MaxFileSizeMB > 0 {
				maxFileSizeMB = plan.MaxFileSizeMB
			}
			if plan.MaxStorageMB != nil {
				limitMB = *plan.MaxStorageMB
				unlimited = false
			} else {
				unlimited = true
			}
		}
	}
	return inertia.Render("FileManager/Index", inertia.Props{
		"projects": projects,
		"storageUsage": map[string]any{
			"used_bytes":  totalBytes,
			"limit_bytes": nil,
			"limit_mb":    limitMB,
			"used_mb":     float64(totalBytes) / (1024 * 1024),
			"percentage":  0,
			"unlimited":   unlimited,
		},
		"planLimits": map[string]any{
			"enabled":          enabled,
			"max_file_size_mb": maxFileSizeMB,
			"allowed_types":    nil,
		},
	})
}

func DatabaseIndex(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	projects, _ := model.Query[models.Project]().Where("user_id", "=", user.ID).WhereNull("deleted_at").Get(r)
	if projects == nil {
		projects = []models.Project{}
	}
	firebaseEnabled := user.IsAdmin()
	if !firebaseEnabled {
		if plan, err := user.CurrentPlan(r); err == nil && plan != nil {
			firebaseEnabled = plan.EnableFirebase
		}
	}
	return inertia.Render("Database/Index", inertia.Props{
		"projects":             projects,
		"firebaseEnabled":      firebaseEnabled,
		"systemFirebaseConfig": nil,
		"adminSdkConfigured":   false,
	})
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	p, err := model.Query[models.Project]().
		Where("id", "=", r.PathValue("project")).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	files, err := model.Query[models.ProjectFile]().Where("project_id", "=", p.ID).OrderByDesc("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if files == nil {
		files = []models.ProjectFile{}
	}
	return web.JSON(map[string]any{"files": files})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	p, err := model.Query[models.Project]().
		Where("id", "=", r.PathValue("project")).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := r.ParseMultipartForm(50 << 20); err != nil {
		return web.JSON(map[string]any{"error": "Invalid multipart upload"}).WithStatus(http.StatusBadRequest)
	}
	fh, header, err := r.FormFile("file")
	if err != nil {
		return web.JSON(map[string]any{"error": "Missing file field"}).WithStatus(http.StatusUnprocessableEntity)
	}
	defer fh.Close()

	origName := filepath.Base(header.Filename)
	randBuf := make([]byte, 8)
	_, _ = rand.Read(randBuf)
	storedName := hex.EncodeToString(randBuf) + "_" + strings.ReplaceAll(origName, " ", "_")
	dir := filepath.Join("storage", "app", "public", "projects", p.ID, "files")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return web.Fail(err)
	}
	fullPath := filepath.Join(dir, storedName)
	dst, err := os.Create(fullPath)
	if err != nil {
		return web.Fail(err)
	}
	hasher := sha256.New()
	written, err := io.Copy(io.MultiWriter(dst, hasher), fh)
	_ = dst.Close()
	if err != nil {
		_ = os.Remove(fullPath)
		return web.Fail(err)
	}
	mimeType := header.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	checksum := hex.EncodeToString(hasher.Sum(nil))
	pf := models.ProjectFile{
		ProjectID:        p.ID,
		Filename:         storedName,
		OriginalFilename: origName,
		Path:             fullPath,
		MimeType:         mimeType,
		Size:             written,
		Source:           "upload",
		Checksum:         &checksum,
	}
	if err := model.Create(r, &pf); err != nil {
		_ = os.Remove(fullPath)
		return web.Fail(err)
	}
	p.StorageUsedBytes += written
	_ = model.Save(r, &p)
	return web.JSON(map[string]any{"file": pf}).WithStatus(http.StatusCreated)
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	p, err := model.Query[models.Project]().
		Where("id", "=", r.PathValue("project")).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	fid, err := strconv.ParseInt(r.PathValue("file"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	pf, err := model.Query[models.ProjectFile]().Where("id", "=", fid).Where("project_id", "=", p.ID).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if _, err := os.Stat(pf.Path); err != nil {
		return web.Abort(http.StatusNotFound)
	}
	return web.File(pf.Path)
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	p, err := model.Query[models.Project]().
		Where("id", "=", r.PathValue("project")).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	fid, err := strconv.ParseInt(r.PathValue("file"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	pf, err := model.Query[models.ProjectFile]().Where("id", "=", fid).Where("project_id", "=", p.ID).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	_ = os.Remove(pf.Path)
	_ = model.Delete(r, &pf)
	if p.StorageUsedBytes >= pf.Size {
		p.StorageUsedBytes -= pf.Size
	} else {
		p.StorageUsedBytes = 0
	}
	_ = model.Save(r, &p)
	return web.JSON(map[string]any{"ok": true})
}

func Usage(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	p, err := model.Query[models.Project]().
		Where("id", "=", r.PathValue("project")).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	count, _ := model.Query[models.ProjectFile]().Where("project_id", "=", p.ID).Count(r)
	return web.JSON(map[string]any{
		"used_bytes": p.StorageUsedBytes,
		"used_mb":    float64(p.StorageUsedBytes) / (1024 * 1024),
		"file_count": count,
		"unlimited":  true,
	})
}

func resolvePreviewRoot(p models.Project) string {
	candidates := []string{}
	if p.BuildPath != nil && *p.BuildPath != "" {
		candidates = append(candidates, *p.BuildPath)
	}
	if wsEnv := os.Getenv("CODER_WORKSPACES_DIR"); wsEnv != "" {
		candidates = append(candidates, filepath.Join(wsEnv, p.ID, "dist"))
	}
	candidates = append(candidates,
		filepath.Join("storage", "app", "public", "previews", p.ID),
		filepath.Join("storage", "app", "previews", p.ID),
		filepath.Join("..", "builder", "storage", "workspaces", p.ID, "dist"),
		filepath.Join("..", "builder", "workspaces", p.ID, "dist"),
	)
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			return c
		}
	}
	return ""
}

func serveHTMLWithBase(indexPath, baseHref string) *web.Response {
	raw, err := os.ReadFile(indexPath)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	html := string(raw)
	baseTag := `<base href="` + baseHref + `">`
	if !strings.Contains(html, "<base ") {
		if strings.Contains(html, "<head>") {
			html = strings.Replace(html, "<head>", "<head>\n  "+baseTag, 1)
		} else {
			html = baseTag + "\n" + html
		}
	}
	// Rewrite root-absolute asset URLs (e.g. /assets/... or /images/...) to project-scoped paths
	html = strings.ReplaceAll(html, `src="/assets/`, `src="`+baseHref+`assets/`)
	html = strings.ReplaceAll(html, `href="/assets/`, `href="`+baseHref+`assets/`)
	html = strings.ReplaceAll(html, `src="/images/`, `src="`+baseHref+`images/`)
	html = strings.ReplaceAll(html, `href="/images/`, `href="`+baseHref+`images/`)
	return web.HTML(html)
}

func serveProjectStatic(r *web.Request, p models.Project, mountPrefix string) *web.Response {
	root := resolvePreviewRoot(p)
	if root == "" {
		return web.Abort(http.StatusNotFound)
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	baseHref := "/" + mountPrefix + "/" + p.ID + "/"
	rel := strings.TrimPrefix(r.PathValue("path"), "/")
	if rel == "" || rel == "index.html" {
		index := filepath.Join(absRoot, "index.html")
		if _, err := os.Stat(index); err == nil {
			return serveHTMLWithBase(index, baseHref)
		}
		return web.Abort(http.StatusNotFound)
	}
	target := filepath.Clean(filepath.Join(absRoot, rel))
	if target != absRoot && !strings.HasPrefix(target, absRoot+string(os.PathSeparator)) {
		return web.Abort(http.StatusForbidden)
	}
	st, err := os.Stat(target)
	if err != nil || st.IsDir() {
		// Never return HTML for missing static assets (JS/CSS/images)
		ext := strings.ToLower(filepath.Ext(rel))
		if ext != "" && ext != ".html" {
			return web.Abort(http.StatusNotFound)
		}
		index := filepath.Join(absRoot, "index.html")
		if _, err2 := os.Stat(index); err2 == nil {
			return serveHTMLWithBase(index, baseHref)
		}
		return web.Abort(http.StatusNotFound)
	}
	return web.File(target)
}

func ServePreview(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	p, err := model.Query[models.Project]().Where("id", "=", r.PathValue("project")).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if !p.IsPublic && (user == nil || (user.ID != p.UserID && !user.IsAdmin())) {
		return web.Abort(http.StatusForbidden)
	}
	return serveProjectStatic(r, p, "preview")
}

func ServeApp(r *web.Request) *web.Response {
	p, err := model.Query[models.Project]().Where("id", "=", r.PathValue("project")).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	user := models.CurrentUser(r)
	if !p.IsPublic && p.PublishedVisibility != "public" && (user == nil || (user.ID != p.UserID && !user.IsAdmin())) {
		return web.Abort(http.StatusForbidden)
	}
	return serveProjectStatic(r, p, "app")
}
