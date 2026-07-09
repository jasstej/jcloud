package search

import (
	"mime"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	typeRegexp     = regexp.MustCompile(`type:(\w+)`)
	sizeGtRegexp   = regexp.MustCompile(`size>(\d+)(\w*)`)
	sizeLtRegexp   = regexp.MustCompile(`size<(\d+)(\w*)`)
	modifiedRegexp = regexp.MustCompile(`modified:(\w+)`)
)

type condition func(path string, f os.FileInfo) bool

func parseSize(numStr, unitStr string) int64 {
	num, _ := strconv.ParseInt(numStr, 10, 64)
	unitStr = strings.ToLower(unitStr)
	switch unitStr {
	case "kb", "k":
		return num * 1024
	case "mb", "m":
		return num * 1024 * 1024
	case "gb", "g":
		return num * 1024 * 1024 * 1024
	default:
		return num
	}
}

func extensionCondition(extension string) condition {
	return func(path string, f os.FileInfo) bool {
		return filepath.Ext(path) == "."+extension
	}
}

func imageCondition(path string, f os.FileInfo) bool {
	extension := filepath.Ext(path)
	mimetype := mime.TypeByExtension(extension)
	return strings.HasPrefix(mimetype, "image")
}

func audioCondition(path string, f os.FileInfo) bool {
	extension := filepath.Ext(path)
	mimetype := mime.TypeByExtension(extension)
	return strings.HasPrefix(mimetype, "audio")
}

func videoCondition(path string, f os.FileInfo) bool {
	extension := filepath.Ext(path)
	mimetype := mime.TypeByExtension(extension)
	return strings.HasPrefix(mimetype, "video")
}

func sizeGtCondition(limit int64) condition {
	return func(path string, f os.FileInfo) bool {
		if f == nil {
			return false
		}
		return f.Size() > limit
	}
}

func sizeLtCondition(limit int64) condition {
	return func(path string, f os.FileInfo) bool {
		if f == nil {
			return false
		}
		return f.Size() < limit
	}
}

func modifiedCondition(duration time.Duration) condition {
	return func(path string, f os.FileInfo) bool {
		if f == nil {
			return false
		}
		return time.Since(f.ModTime()) < duration
	}
}

func parseSearch(value string) *searchOptions {
	opts := &searchOptions{
		CaseSensitive: strings.Contains(value, "case:sensitive"),
		Conditions:    []condition{},
		Terms:         []string{},
	}

	// removes the options from the value
	value = strings.ReplaceAll(value, "case:insensitive", "")
	value = strings.ReplaceAll(value, "case:sensitive", "")
	value = strings.TrimSpace(value)

	types := typeRegexp.FindAllStringSubmatch(value, -1)
	for _, t := range types {
		if len(t) < 2 {
			continue
		}

		switch t[1] {
		case "image":
			opts.Conditions = append(opts.Conditions, imageCondition)
		case "audio", "music":
			opts.Conditions = append(opts.Conditions, audioCondition)
		case "video":
			opts.Conditions = append(opts.Conditions, videoCondition)
		case "dir", "folder":
			opts.Conditions = append(opts.Conditions, func(path string, f os.FileInfo) bool {
				return f != nil && f.IsDir()
			})
		default:
			opts.Conditions = append(opts.Conditions, extensionCondition(t[1]))
		}
	}
	if len(types) > 0 {
		value = typeRegexp.ReplaceAllString(value, "")
	}

	// Size Greater Than
	gts := sizeGtRegexp.FindAllStringSubmatch(value, -1)
	for _, gt := range gts {
		if len(gt) >= 2 {
			limit := parseSize(gt[1], gt[2])
			opts.Conditions = append(opts.Conditions, sizeGtCondition(limit))
		}
	}
	if len(gts) > 0 {
		value = sizeGtRegexp.ReplaceAllString(value, "")
	}

	// Size Less Than
	lts := sizeLtRegexp.FindAllStringSubmatch(value, -1)
	for _, lt := range lts {
		if len(lt) >= 2 {
			limit := parseSize(lt[1], lt[2])
			opts.Conditions = append(opts.Conditions, sizeLtCondition(limit))
		}
	}
	if len(lts) > 0 {
		value = sizeLtRegexp.ReplaceAllString(value, "")
	}

	// Date Modified
	mods := modifiedRegexp.FindAllStringSubmatch(value, -1)
	for _, mod := range mods {
		if len(mod) >= 2 {
			switch mod[1] {
			case "today":
				opts.Conditions = append(opts.Conditions, modifiedCondition(24*time.Hour))
			case "yesterday":
				opts.Conditions = append(opts.Conditions, modifiedCondition(48*time.Hour))
			case "last7days":
				opts.Conditions = append(opts.Conditions, modifiedCondition(7*24*time.Hour))
			case "last30days":
				opts.Conditions = append(opts.Conditions, modifiedCondition(30*24*time.Hour))
			}
		}
	}
	if len(mods) > 0 {
		value = modifiedRegexp.ReplaceAllString(value, "")
	}

	// If it's case insensitive, put everything in lowercase.
	if !opts.CaseSensitive {
		value = strings.ToLower(value)
	}

	// Remove the spaces from the search value.
	value = strings.TrimSpace(value)

	if value == "" {
		return opts
	}

	// if the value starts with " and finishes what that character, we will
	// only search for that term
	if value[0] == '"' && value[len(value)-1] == '"' {
		unique := strings.TrimPrefix(value, "\"")
		unique = strings.TrimSuffix(unique, "\"")

		opts.Terms = []string{unique}
		return opts
	}

	opts.Terms = strings.Split(value, " ")
	return opts
}
