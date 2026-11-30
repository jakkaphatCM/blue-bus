// Package engine is a thin wrapper over the Gin web framework that gives
// handlers a Deeploy-specific *Context instead of a raw *gin.Context.
//
// engine.Context embeds *gin.Context, so every Gin method is still available;
// project-specific helpers are added on top. Engine and RouterGroup mirror
// Gin's routing API but accept engine.HandlerFunc.
//
//	r := engine.Default()
//	r.GET("/ping", func(c *engine.Context) {
//		c.JSON(http.StatusOK, gin.H{"message": "pong"})
//	})
//	r.Run(":8080")
//
// Responses use a standard JSON envelope:
//
//	c.OK(engine.Data{Title: "Users", Items: users, Pagination: &p}) // {"apiVersion":..., "data":{...}}
//	c.Fail(http.StatusNotFound, engine.ErrNotFound, "user not found")  // {"apiVersion":..., "error":{...}}
//
// OpenAPI docs are built from code. Chain Doc on any route; only routes with
// Doc appear in the spec:
//
//	r.GET("/users/:id", getUser).Doc(
//		engine.Summary("Get user"),
//		engine.Tags("users"),
//		engine.In[GetUserIn](),  // path/query/header/json fields via struct tags
//		engine.Out[User](http.StatusOK),
//		engine.Out[Error](http.StatusNotFound),
//	)
//	r.ServeSpec("/docs/openapi.json", engine.DocsInfo{Title: "API", Version: "1.0.0"})
//
// Install engine/plugin-docs for Swagger UI (r.Swagger) and Scalar (r.Scalar).
//
// Installed by the banana CLI (you own this code; edit freely):
//
//	banana install engine/base
package engine
