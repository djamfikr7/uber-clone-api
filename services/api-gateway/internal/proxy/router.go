package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/gin-gonic/gin"
)

type ServiceRouter struct {
	userService         string
	driverService       string
	tripService         string
	pricingService      string
	paymentService      string
	notificationService string
	mapService          string
}

func NewServiceRouter(
	userService, driverService, tripService, pricingService,
	paymentService, notificationService, mapService string,
) *ServiceRouter {
	return &ServiceRouter{
		userService:         userService,
		driverService:       driverService,
		tripService:         tripService,
		pricingService:      pricingService,
		paymentService:      paymentService,
		notificationService: notificationService,
		mapService:          mapService,
	}
}

func (r *ServiceRouter) SetupRoutes(g *gin.Engine) {
	api := g.Group("/api/v1")
	{
		r.setupUserRoutes(api)
		r.setupDriverRoutes(api)
		r.setupTripRoutes(api)
		r.setupPricingRoutes(api)
		r.setupPaymentRoutes(api)
		r.setupNotificationRoutes(api)
		r.setupMapRoutes(api)
	}
}

func (r *ServiceRouter) setupUserRoutes(api *gin.RouterGroup) {
	users := api.Group("/users")
	users.Use(proxyMiddleware(r.userService))
	{
		users.GET("/*path", gin.WrapF(proxyHandler(r.userService)))
		users.POST("/*path", gin.WrapF(proxyHandler(r.userService)))
		users.PUT("/*path", gin.WrapF(proxyHandler(r.userService)))
		users.DELETE("/*path", gin.WrapF(proxyHandler(r.userService)))
	}
}

func (r *ServiceRouter) setupDriverRoutes(api *gin.RouterGroup) {
	drivers := api.Group("/drivers")
	drivers.Use(proxyMiddleware(r.driverService))
	{
		drivers.GET("/*path", gin.WrapF(proxyHandler(r.driverService)))
		drivers.POST("/*path", gin.WrapF(proxyHandler(r.driverService)))
		drivers.PUT("/*path", gin.WrapF(proxyHandler(r.driverService)))
		drivers.DELETE("/*path", gin.WrapF(proxyHandler(r.driverService)))
	}
}

func (r *ServiceRouter) setupTripRoutes(api *gin.RouterGroup) {
	trips := api.Group("/trips")
	trips.Use(proxyMiddleware(r.tripService))
	{
		trips.GET("/*path", gin.WrapF(proxyHandler(r.tripService)))
		trips.POST("/*path", gin.WrapF(proxyHandler(r.tripService)))
		trips.PUT("/*path", gin.WrapF(proxyHandler(r.tripService)))
		trips.DELETE("/*path", gin.WrapF(proxyHandler(r.tripService)))
	}
}

func (r *ServiceRouter) setupPricingRoutes(api *gin.RouterGroup) {
	pricing := api.Group("/pricing")
	pricing.Use(proxyMiddleware(r.pricingService))
	{
		pricing.GET("/*path", gin.WrapF(proxyHandler(r.pricingService)))
		pricing.POST("/*path", gin.WrapF(proxyHandler(r.pricingService)))
	}
}

func (r *ServiceRouter) setupPaymentRoutes(api *gin.RouterGroup) {
	payments := api.Group("/payments")
	payments.Use(proxyMiddleware(r.paymentService))
	{
		payments.GET("/*path", gin.WrapF(proxyHandler(r.paymentService)))
		payments.POST("/*path", gin.WrapF(proxyHandler(r.paymentService)))
	}
}

func (r *ServiceRouter) setupNotificationRoutes(api *gin.RouterGroup) {
	notifications := api.Group("/notifications")
	notifications.Use(proxyMiddleware(r.notificationService))
	{
		notifications.GET("/*path", gin.WrapF(proxyHandler(r.notificationService)))
		notifications.POST("/*path", gin.WrapF(proxyHandler(r.notificationService)))
	}
}

func (r *ServiceRouter) setupMapRoutes(api *gin.RouterGroup) {
	maps := api.Group("/maps")
	maps.Use(proxyMiddleware(r.mapService))
	{
		maps.GET("/*path", gin.WrapF(proxyHandler(r.mapService)))
		maps.POST("/*path", gin.WrapF(proxyHandler(r.mapService)))
	}
}

func proxyMiddleware(target string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.URL.Path = c.Param("path")
		proxy := httputil.NewSingleHostReverseProxy(&url.URL{
			Scheme: "http",
			Host:   extractHost(target),
			Path:   "",
		})
		proxy.ServeHTTP(c.Writer, c.Request)
		c.Abort()
	}
}

func proxyHandler(target string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		proxy := httputil.NewSingleHostReverseProxy(&url.URL{
			Scheme: "http",
			Host:   extractHost(target),
			Path:   r.URL.Path,
		})
		proxy.ServeHTTP(w, r)
	}
}

func extractHost(target string) string {
	u, err := url.Parse(target)
	if err != nil {
		return target
	}
	return u.Host
}
