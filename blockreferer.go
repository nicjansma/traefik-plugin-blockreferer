// Package blockreferer is a Traefik middleware plugin that blocks requests
// whose Referer matches a configured regular expression (403 Forbidden).
//
// Similar Apache rule:
//
// RewriteCond %{HTTP_REFERER} ^https?://(?:www\.)?example\.com\.(?:[:/]|$) [NC]
// RewriteRule ^/ - [F,L]
//
// but at the Traefik edge, so the request never reaches the backend.
package traefik_plugin_blockreferer

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"regexp"
)

// Config holds the plugin configuration.
type Config struct {
	// Regex is a list of regular expressions matched against the Referer header.
	// If any matches, the request is blocked with 403.
	Regex []string `json:"regex,omitempty"`

	// RegexAllow is a list of regular expressions matched against the Referer
	// header. If any matches, the request is allowed (bypasses Regex) — a
	// safety valve for false positives.
	RegexAllow []string `json:"regexAllow,omitempty"`

	// Log enables writing a JSON line to the Traefik log for each blocked
	// request. Off by default: Traefik captures plugin log output at ERR
	// level, so per-block logging floods the error log. Blocked requests
	// still appear as 403s in the Traefik access log.
	Log bool `json:"log,omitempty"`
}

// CreateConfig creates and initializes the plugin configuration.
func CreateConfig() *Config {
	return &Config{
		Regex:      make([]string, 0),
		RegexAllow: make([]string, 0),
	}
}

// BlockReferer is the middleware plugin type.
type BlockReferer struct {
	name         string
	next         http.Handler
	regexpsAllow []*regexp.Regexp
	regexpsDeny  []*regexp.Regexp
	log          bool
}

// BlockedMessage is the JSON detail logged when a request is blocked.
type BlockedMessage struct {
	Regex      int    `json:"regex"`
	Referer    string `json:"referer"`
	RemoteAddr string `json:"ip"`
	Host       string `json:"host"`
	RequestURI string `json:"uri"`
}

// New creates and returns a plugin instance.
func New(_ context.Context, next http.Handler, config *Config, name string) (http.Handler, error) {
	regexpsAllow := make([]*regexp.Regexp, len(config.RegexAllow))
	regexpsDeny := make([]*regexp.Regexp, len(config.Regex))

	for index, regex := range config.RegexAllow {
		// Case-insensitive
		re, err := regexp.Compile(`(?i)` + regex)
		if err != nil {
			return nil, err
		}
		regexpsAllow[index] = re
	}

	for index, regex := range config.Regex {
		// Case-insensitive
		re, err := regexp.Compile(`(?i)` + regex)
		if err != nil {
			return nil, err
		}
		regexpsDeny[index] = re
	}

	return &BlockReferer{
		name:         name,
		next:         next,
		regexpsAllow: regexpsAllow,
		regexpsDeny:  regexpsDeny,
		log:          config.Log,
	}, nil
}

func (b *BlockReferer) ServeHTTP(res http.ResponseWriter, req *http.Request) {
	if req == nil {
		b.next.ServeHTTP(res, req)
		return
	}

	referer := req.Header.Get("Referer")

	for _, re := range b.regexpsAllow {
		if re.MatchString(referer) {
			b.next.ServeHTTP(res, req)
			return
		}
	}

	for index, re := range b.regexpsDeny {
		if re.MatchString(referer) {
			if b.log {
				message := &BlockedMessage{
					Regex:      index,
					Referer:    referer,
					RemoteAddr: req.RemoteAddr,
					Host:       req.Host,
					RequestURI: req.RequestURI,
				}

				jsonMessage, err := json.Marshal(message)
				if err == nil {
					log.Printf("%s: %s", b.name, jsonMessage)
				}
			}

			res.WriteHeader(http.StatusForbidden)
			return
		}
	}

	b.next.ServeHTTP(res, req)
}
