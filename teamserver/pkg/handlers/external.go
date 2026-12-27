package handlers

import (
    "net/http"

    "Mugen/pkg/colors"
    "Mugen/pkg/logger"
    "encoding/hex"

    "github.com/gin-gonic/gin"
)

func NewExternal(WebSocketEngine any, Config ExternalConfig) *External {
    var external = new(External)

    external.engine = WebSocketEngine.(*gin.Engine)
    external.Config = Config
    external.rateLimit = newAgentIPRateLimiter(AgentIPRateLimitPerMinute)

    return external
}

func (e *External) Start() {
    logger.Info("Started \"" + colors.Green(e.Config.Name) + "\" listener: " + colors.BlueUnderline("external://"+e.Config.Endpoint))

    pk := e.Teamserver.ListenerAdd("", LISTENER_EXTERNAL, e)
    e.Teamserver.EventAppend(pk)
    e.Teamserver.EventBroadcast("", pk)
}

// Request
// The way the external c2 handles or parses the request is like the HTTP listener.
// Only one agent package can be parsed (at least for the demon agent).
// for 3rd party agents you have more power over the packages since
// the teamserver won't parse them.
func (e *External) Request(ctx *gin.Context) {
    logger.Debug("ExternalC2 [" + e.Config.Name + "] client connected")

    externalIP := listenerClientIP(ctx, false)
    if e.rateLimit != nil && !e.rateLimit.allow(externalIP) {
        logger.Warn("external C2 rate limit exceeded from " + externalIP)
        ctx.Status(http.StatusNotFound)
        return
    }

    Body, err := readAgentHTTPBody(ctx.Request.Body)
    if err != nil {
        logger.Warn("external C2 body: " + err.Error())
        ctx.Status(http.StatusNotFound)
        return
    }

    logger.Debug(" - Exc2 Host : " + ctx.Request.Host)
    logger.Debug(" - Exc2 Body : \n" + hex.Dump(Body))

    if Response, Success := parseAgentRequest(e.Teamserver, Body, externalIP, e.Config.Name+" [EXTERNAL]"); Success {
        _, err := ctx.Writer.Write(Response.Bytes())
        if err != nil {
            logger.Debug("Failed to write to request: " + err.Error())
            ctx.Status(http.StatusNotFound)
            return
        }
    } else {
        ctx.AbortWithStatus(http.StatusNotFound)
        return
    }

    ctx.AbortWithStatus(http.StatusOK)
    return
}
