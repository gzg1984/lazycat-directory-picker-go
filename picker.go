package directorypicker

import (
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
)

type Config struct {
	InternalRoot         string
	ExternalRoot         string
	ExcludedExternalDirs []string
	RoutePrefix          string
}

type Picker struct {
	config Config
}

type Device struct {
	Name string `json:"name"`
}

type Entry struct {
	Name  string `json:"name"`
	IsDir bool   `json:"isDir"`
	Size  int64  `json:"size"`
}

func New(config Config) *Picker {
	if config.RoutePrefix == "" {
		config.RoutePrefix = "/api/directory-picker"
	}
	return &Picker{config: config}
}

func (p *Picker) Register(engine *gin.Engine) {
	prefix := strings.TrimRight(p.config.RoutePrefix, "/")
	engine.GET(prefix+"/devices", p.ListDevices)
	engine.GET(prefix+"/options", p.ListOptions)
}

func (p *Picker) ListDevices(c *gin.Context) {
	entries, err := os.ReadDir(p.config.ExternalRoot)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to read external root"})
		return
	}

	excluded := make(map[string]struct{}, len(p.config.ExcludedExternalDirs))
	for _, name := range p.config.ExcludedExternalDirs {
		excluded[name] = struct{}{}
	}

	devices := make([]Device, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if _, skip := excluded[name]; skip {
			continue
		}
		devices = append(devices, Device{Name: name})
	}
	sort.Slice(devices, func(i, j int) bool { return devices[i].Name < devices[j].Name })
	c.JSON(http.StatusOK, gin.H{"devices": devices})
}

func (p *Picker) ListOptions(c *gin.Context) {
	internalValue := strings.TrimSpace(c.Query("internal"))
	internal := internalValue == "" || internalValue == "true" || internalValue == "1"
	externalDeviceName := strings.TrimSpace(c.Query("external_device_name"))
	includeFiles := strings.TrimSpace(c.Query("include_files")) == "true" ||
		strings.TrimSpace(c.Query("include_files")) == "1"
	extensions := parseExtensionFilter(c.Query("extensions"))

	dir, err := normalizeBrowseRelativePath(c.Query("dir"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid dir: " + err.Error()})
		return
	}

	root := p.config.InternalRoot
	if !internal {
		deviceName, err := normalizeExternalDeviceName(externalDeviceName, p.config.ExcludedExternalDirs)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid external_device_name: " + err.Error()})
			return
		}
		externalDeviceName = deviceName
		root = filepath.Join(p.config.ExternalRoot, filepath.FromSlash(deviceName))
		if !isWithinRoot(p.config.ExternalRoot, root) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "external device out of root"})
			return
		}
	}

	target := root
	if dir != "" {
		target = filepath.Join(root, filepath.FromSlash(dir))
	}
	if !isWithinRoot(root, target) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dir out of root"})
		return
	}

	info, err := os.Stat(target)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "directory not found"})
		return
	}
	if !info.IsDir() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "path is not a directory"})
		return
	}

	entries, err := os.ReadDir(target)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to read directory"})
		return
	}

	folders := make([]Entry, 0, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if entry.IsDir() {
			folders = append(folders, Entry{Name: entry.Name(), IsDir: true})
			continue
		}
		if !includeFiles {
			continue
		}
		if len(extensions) > 0 && !extensionAllowed(entry.Name(), extensions) {
			continue
		}
		folders = append(folders, Entry{Name: entry.Name(), IsDir: false, Size: info.Size()})
	}
	sort.Slice(folders, func(i, j int) bool {
		if folders[i].IsDir != folders[j].IsDir {
			return folders[i].IsDir
		}
		return strings.ToLower(folders[i].Name) < strings.ToLower(folders[j].Name)
	})

	c.JSON(http.StatusOK, gin.H{
		"dir":                  dir,
		"internal":             internal,
		"external_device_name": externalDeviceName,
		"entries":              folders,
	})
}

func parseExtensionFilter(value string) []string {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" {
		return nil
	}
	raw := strings.Split(value, ",")
	extensions := make([]string, 0, len(raw))
	seen := make(map[string]struct{}, len(raw))
	for _, item := range raw {
		item = strings.TrimPrefix(strings.TrimSpace(strings.ToLower(item)), ".")
		if item == "" {
			continue
		}
		if _, exists := seen[item]; exists {
			continue
		}
		seen[item] = struct{}{}
		extensions = append(extensions, item)
	}
	return extensions
}

func extensionAllowed(name string, extensions []string) bool {
	extension := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	for _, allowed := range extensions {
		if extension == allowed {
			return true
		}
	}
	return false
}

func normalizeBrowseRelativePath(value string) (string, error) {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\\", "/"))
	if value == "" || value == "." || value == "/" {
		return "", nil
	}
	value = strings.TrimPrefix(value, "/")
	cleaned := path.Clean(value)
	if cleaned == "." {
		return "", nil
	}
	if cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("path traversal is not allowed")
	}
	return cleaned, nil
}

func normalizeExternalDeviceName(value string, excluded []string) (string, error) {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\\", "/"))
	if value == "" {
		return "", fmt.Errorf("external_device_name required")
	}
	if strings.Contains(value, "/") {
		return "", fmt.Errorf("path separator is not allowed")
	}
	cleaned := path.Clean(value)
	if cleaned == "" || cleaned == "." || cleaned == ".." || strings.Contains(cleaned, "/") {
		return "", fmt.Errorf("invalid device name")
	}
	for _, name := range excluded {
		if cleaned == name {
			return "", fmt.Errorf("device is not selectable")
		}
	}
	return cleaned, nil
}

func isWithinRoot(root string, target string) bool {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return false
	}
	targetAbs, err := filepath.Abs(target)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(rootAbs, targetAbs)
	if err != nil {
		return false
	}
	return rel == "." || (!strings.HasPrefix(rel, "..") && rel != "")
}
