// Package composeModel holds cross-entity query results (joins, aggregates).
package composeModel

import "github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"

// AuthContext is a session joined with its owner, loaded in one query by the
// auth middleware and the refresh flow.
type AuthContext struct {
	Session models.Session
	User    models.User
}
