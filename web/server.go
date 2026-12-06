package web

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"smart-home/config"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	privateauth "github.com/wancer/go-private-auth"
)

type Server struct {
	cfg    *config.WebConfig
	router *chi.Mux
	ws     *WebSocketServer
}

func NewWebServer(
	cfg *config.WebConfig,
	auth *privateauth.Auth,
	ws *WebSocketServer,
	sensors *SensorsController,
	daily *SensorsDailyController,
	configurable *SensorsConfigurableController,
	devices *DevicesController,
	control *DeviceControlController,
	timers *DeviceTimersController,
	rules *DeviceRulesController,
	ir *IrController,
	irRules *IrRulesController,
	notifications *NotificationsController,
	push *PushController,
) *Server {
	r := chi.NewMux()

	// Cors for all
	if cfg.Cors.Allowed {
		r.Use(cors.Handler(cors.Options{
			AllowedOrigins:   []string{cfg.Cors.Host},
			AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "Accept"},
			AllowCredentials: false,
		}))
	}

	// Protected classic routes
	r.Group(func(r chi.Router) {
		// Auth
		r.Use(authLogMiddleware)
		r.Use(auth.RequireHeader())

		// Routing
		r.Get("/api/sensors", sensors.GetMulti)
		r.Get("/api/devices/{deviceId}/sensors/daily", daily.Get)
		r.Get("/api/devices/{deviceId}/sensors/{duration}/{scale}", configurable.Get)
		r.Get("/api/devices/{deviceId}/control", control.Get)
		r.Post("/api/devices/{deviceId}/control", control.Do)
		r.Get("/api/devices/{deviceId}/led", control.GetLed)
		r.Get("/api/devices/{deviceId}/timing", control.GetTiming)
		r.Get("/api/devices/{deviceId}/hardware", control.GetHardware)
		r.Post("/api/devices/{deviceId}/firmware/upgrade", control.UpgradeFirmware)
		r.Post("/api/devices/{deviceId}/safeboot/exit", control.ExitSafeboot)
		r.Post("/api/devices/{deviceId}/identify", control.Identify)
		r.Get("/api/devices/{deviceId}/mq", control.GetMq)
		r.Put("/api/devices/{deviceId}/mq", control.SetMq)
		r.Post("/api/devices/{deviceId}/mq/calibrate", control.CalibrateMq)
		r.Get("/api/devices/{deviceId}/timers", timers.Get)
		r.Post("/api/devices/{deviceId}/timers/{n}", timers.Set)
		r.Get("/api/devices/{deviceId}/rules", rules.Get)
		r.Post("/api/devices/{deviceId}/rules/{n}", rules.Set)
		r.Get("/api/devices/{deviceId}/ir", ir.Get)
		r.Post("/api/devices/{deviceId}/ir", ir.Create)
		r.Put("/api/devices/{deviceId}/ir/{signalId}", ir.Update)
		r.Delete("/api/devices/{deviceId}/ir/{signalId}", ir.Delete)
		r.Post("/api/devices/{deviceId}/ir/{signalId}/send", ir.Send)
		r.Get("/api/devices/{deviceId}/ir/received", irRules.Received)
		r.Get("/api/devices/{deviceId}/ir/rules", irRules.Get)
		r.Post("/api/devices/{deviceId}/ir/rules", irRules.Create)
		r.Put("/api/devices/{deviceId}/ir/rules/{ruleId}", irRules.Update)
		r.Delete("/api/devices/{deviceId}/ir/rules/{ruleId}", irRules.Delete)
		r.Get("/api/devices/{deviceId}/notifications", notifications.Get)
		r.Post("/api/devices/{deviceId}/notifications", notifications.Create)
		r.Put("/api/devices/{deviceId}/notifications/{ruleId}", notifications.Update)
		r.Delete("/api/devices/{deviceId}/notifications/{ruleId}", notifications.Delete)
		r.Post("/api/notifications/test", notifications.Test)
		r.Get("/api/notifications/history", push.History)
		r.Post("/api/push/register", push.Register)
		r.Post("/api/push/unregister", push.Unregister)
		r.Post("/api/push/test", push.Test)
		r.Get("/api/devices", devices.GetAll)
		r.Post("/api/devices", devices.Create)
		r.Get("/api/devices/{deviceId}", devices.Get)
		r.Put("/api/devices/{deviceId}", devices.Update)
		r.Delete("/api/devices/{deviceId}", devices.Delete)
		r.Delete("/api/devices/{deviceId}/sensors", devices.WipeSensorData)
		r.Put("/api/devices/{deviceId}/dashboard", devices.UpdateDashboard)
		r.Put("/api/devices/{deviceId}/series/{seriesId}", devices.UpdateSeries)
		r.Post("/api/devices/{deviceId}/profile/refresh", devices.RefreshProfile)
		r.Get("/api/auth/verify", auth.VerifyHandler)
		r.Post("/api/auth/refresh", auth.RefreshHandler)
	})

	// Protected WS route
	r.Group(func(r chi.Router) {
		// Auth: browsers can't set headers on WebSockets, so the JWT is in ?jwt=
		r.Use(authLogMiddleware)
		r.Use(auth.RequireQuery())

		// Routing
		r.Get("/api/ws", ws.handleConnections)
	})

	// Public routes
	// Routing
	r.Method(http.MethodPost, "/api/auth/login", auth.LoginHandler()) // rate limited

	return &Server{
		cfg:    cfg,
		router: r,
	}
}

func (s *Server) Start(ctx context.Context) error {

	server := &http.Server{
		Addr:              s.cfg.Host,
		Handler:           s.router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    16 << 10,
		BaseContext: func(_ net.Listener) context.Context {
			return ctx
		},
	}
	slog.Info("Listening on " + server.Addr)
	err := server.ListenAndServe()

	return err
}

func authLogMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wrapped := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(wrapped, r)

		if wrapped.Status() == http.StatusOK {
			return
		}

		// WS is handled in the WS module
		if wrapped.Status() == 0 {
			if r.URL.Path == "/api/ws" {
				return
			}
		}

		slog.Warn(
			"Failed request",
			"Status",
			wrapped.Status(),
			"URL",
			r.Method+" "+r.URL.Path,
			"Remote",
			r.RemoteAddr,
		)
	})
}
