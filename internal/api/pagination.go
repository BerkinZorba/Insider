package api

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/repository"
)

const (
	defaultListLimit  = 50
	maxListLimit      = 100
	listCursorVersion = 1
	maxCursorLength   = 512
)

var rfc3339Pattern = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}[Tt][0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]+)?([Zz]|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

type listRequest struct {
	filter repository.ListFilter
	after  *repository.ListCursor
	limit  int
}

type listCursorToken struct {
	Version      int    `json:"v"`
	CreatedAt    string `json:"created_at"`
	ID           string `json:"id"`
	FilterDigest string `json:"filter"`
}

func parseListRequest(rawQuery string) (listRequest, *requestProblem) {
	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		return listRequest{}, invalidRequest("", "Invalid query string")
	}
	for _, name := range []string{"status", "channel", "batch_id", "created_from", "created_before", "limit", "cursor"} {
		if values, ok := query[name]; ok && (len(values) != 1 || values[0] == "") {
			return listRequest{}, invalidRequest(name, "Expected one nonempty query value")
		}
	}

	filter, problem := parseListFilter(query)
	if problem != nil {
		return listRequest{}, problem
	}
	result := listRequest{filter: filter, limit: defaultListLimit}
	if value := query.Get("limit"); value != "" {
		limit, err := strconv.Atoi(value)
		if err != nil || limit < 1 || limit > maxListLimit {
			return listRequest{}, invalidRequest("limit", "Must be an integer from 1 to 100")
		}
		result.limit = limit
	}
	if value := query.Get("cursor"); value != "" {
		result.after = decodeListCursor(value, filter)
		if result.after == nil {
			return listRequest{}, invalidRequest("cursor", "Invalid cursor or cursor does not match the filters")
		}
	}
	return result, nil
}

func parseListFilter(query url.Values) (repository.ListFilter, *requestProblem) {
	filter := repository.ListFilter{
		Status:  domain.Status(query.Get("status")),
		Channel: domain.Channel(query.Get("channel")),
	}
	switch filter.Status {
	case "", domain.StatusPending, domain.StatusScheduled, domain.StatusQueued, domain.StatusProcessing,
		domain.StatusDelivered, domain.StatusRetrying, domain.StatusFailed, domain.StatusCancelled:
	default:
		return repository.ListFilter{}, invalidRequest("status", "Unknown notification status")
	}
	switch filter.Channel {
	case "", domain.ChannelSMS, domain.ChannelEmail, domain.ChannelPush:
	default:
		return repository.ListFilter{}, invalidRequest("channel", "Must be sms, email, or push")
	}
	if value := query.Get("batch_id"); value != "" {
		id, ok := canonicalUUID(value)
		if !ok {
			return repository.ListFilter{}, invalidRequest("batch_id", "Expected a UUID")
		}
		filter.BatchID = id
	}
	var problem *requestProblem
	filter.CreatedFrom, problem = parseFilterTime(query, "created_from")
	if problem != nil {
		return repository.ListFilter{}, problem
	}
	filter.CreatedBefore, problem = parseFilterTime(query, "created_before")
	if problem != nil {
		return repository.ListFilter{}, problem
	}
	if filter.CreatedFrom != nil && filter.CreatedBefore != nil && !filter.CreatedBefore.After(*filter.CreatedFrom) {
		return repository.ListFilter{}, invalidRequest("created_before", "Must be later than created_from")
	}
	return filter, nil
}

func parseFilterTime(query url.Values, field string) (*time.Time, *requestProblem) {
	value := query.Get(field)
	if value == "" {
		return nil, nil
	}
	// time.Parse also accepts single-digit hours and out-of-range offsets.
	if rfc3339Pattern.MatchString(value) {
		if parsed, err := time.Parse(time.RFC3339, strings.ToUpper(value)); err == nil {
			utc := parsed.UTC()
			return &utc, nil
		}
	}
	return nil, invalidRequest(field, "Expected an RFC3339 timestamp")
}

func encodeListCursor(cursor repository.ListCursor, filter repository.ListFilter) string {
	token := listCursorToken{
		Version: listCursorVersion, ID: cursor.ID, CreatedAt: formatCursorTime(&cursor.CreatedAt),
		FilterDigest: listFilterDigest(filter),
	}
	raw, _ := json.Marshal(token) // The token contains only strings and an integer.
	return base64.RawURLEncoding.EncodeToString(raw)
}

func decodeListCursor(value string, filter repository.ListFilter) *repository.ListCursor {
	if len(value) > maxCursorLength {
		return nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil || base64.RawURLEncoding.EncodeToString(raw) != value {
		return nil
	}
	var token listCursorToken
	if json.Unmarshal(raw, &token) != nil || token.Version != listCursorVersion || token.FilterDigest != listFilterDigest(filter) {
		return nil
	}
	id, ok := canonicalUUID(token.ID)
	if !ok || id != token.ID {
		return nil
	}
	createdAt, err := time.Parse(time.RFC3339Nano, token.CreatedAt)
	if err != nil || formatCursorTime(&createdAt) != token.CreatedAt {
		return nil
	}
	return &repository.ListCursor{CreatedAt: createdAt, ID: id}
}

func listFilterDigest(filter repository.ListFilter) string {
	// The limit can change between pages. The filter values and sort order
	// determine which rows the saved seek tuple applies to.
	fields := []string{
		"created_at DESC,id DESC", string(filter.Status), string(filter.Channel), filter.BatchID,
		formatCursorTime(filter.CreatedFrom), formatCursorTime(filter.CreatedBefore),
	}
	digest := sha256.Sum256([]byte(strings.Join(fields, "\n")))
	return hex.EncodeToString(digest[:])
}

func formatCursorTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}
