// Command api is the composition root of the modular-monolith backend.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "github.com/mavil-chudomirovich/artist-shop-be/docs/swagger"
	adminimplement "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/admin/application/implement"
	adminappinterface "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/admin/application/interface"
	adminmapper "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/admin/application/mapper"
	adminauditor "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/admin/infrastructure/implement/auditor"
	adminhttp "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/admin/presentation/http"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/modules/auth/application/implement"
	authaccount "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/auth/infrastructure/implement/account"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/modules/auth/infrastructure/implement/auditor"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/modules/auth/infrastructure/implement/email"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/modules/auth/infrastructure/implement/postgres"
	authredis "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/auth/infrastructure/implement/redis"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/modules/auth/infrastructure/implement/token"
	authhttp "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/auth/presentation/http"
	cartimplement "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/cart/application/implement"
	cartmapper "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/cart/application/mapper"
	cartcheckout "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/cart/infrastructure/implement/checkout"
	carthideguard "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/cart/infrastructure/implement/hideguard"
	cartpostgres "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/cart/infrastructure/implement/postgres"
	carthttp "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/cart/presentation/http"
	categoryimplement "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/category/application/implement"
	categorymapper "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/category/application/mapper"
	categoryauditor "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/category/infrastructure/implement/auditor"
	categorypostgres "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/category/infrastructure/implement/postgres"
	categoryvisibility "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/category/infrastructure/implement/visibility"
	categoryhttp "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/category/presentation/http"
	inventoryimplement "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/inventory/application/implement"
	inventorymapper "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/inventory/application/mapper"
	inventoryauditor "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/inventory/infrastructure/implement/auditor"
	inventoryavailability "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/inventory/infrastructure/implement/availability"
	inventorypostgres "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/inventory/infrastructure/implement/postgres"
	inventoryreservation "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/inventory/infrastructure/implement/reservation"
	inventorystatistics "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/inventory/infrastructure/implement/statistics"
	inventoryhttp "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/inventory/presentation/http"
	inventoryworker "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/inventory/presentation/worker"
	orderimplement "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/order/application/implement"
	ordermapper "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/order/application/mapper"
	orderauditor "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/order/infrastructure/implement/auditor"
	orderhideguard "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/order/infrastructure/implement/hideguard"
	ordernotifier "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/order/infrastructure/implement/notifier"
	orderpayment "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/order/infrastructure/implement/payment"
	orderpostgres "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/order/infrastructure/implement/postgres"
	orderssepublisher "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/order/infrastructure/implement/ssepublisher"
	orderstatistics "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/order/infrastructure/implement/statistics"
	orderhttp "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/order/presentation/http"
	orderworker "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/order/presentation/worker"
	paymentimplement "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/payment/application/implement"
	paymentmapper "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/payment/application/mapper"
	paymentauditor "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/payment/infrastructure/implement/auditor"
	paymentcancel "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/payment/infrastructure/implement/payment"
	paymentpayos "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/payment/infrastructure/implement/payos"
	paymentpostgres "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/payment/infrastructure/implement/postgres"
	paymenthttp "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/payment/presentation/http"
	productimplement "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/product/application/implement"
	productappinterface "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/product/application/interface"
	productmapper "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/product/application/mapper"
	productauditor "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/product/infrastructure/implement/auditor"
	productavailability "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/product/infrastructure/implement/availability"
	productcatalog "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/product/infrastructure/implement/catalog"
	producthideguard "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/product/infrastructure/implement/hideguard"
	productpostgres "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/product/infrastructure/implement/postgres"
	variantstate "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/product/infrastructure/implement/variantstate"
	producthttp "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/product/presentation/http"
	showcaseimplement "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/showcase/application/implement"
	showcasepostgres "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/showcase/infrastructure/implement/postgres"
	showcasehttp "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/showcase/presentation/http"
	userimplement "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/user/application/implement"
	userappinterface "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/user/application/interface"
	usermapper "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/user/application/mapper"
	useradministrative "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/user/infrastructure/implement/administrative"
	userauditor "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/user/infrastructure/implement/auditor"
	userpostgres "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/user/infrastructure/implement/postgres"
	userhttp "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/user/presentation/http"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/share/audit"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/share/cache"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/share/config"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/share/database"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/share/database/migrate"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/share/httpserver"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/share/logging"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/share/mailer"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/share/media"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/share/sse"
)

// @title           Sumichi Art Shop API
// @version         1.0
// @description     Modular-monolith backend for the artist shop.
// @description     Every business endpoint is mounted under /api/v1 and uses the shared success/error envelope.
// @BasePath        /api/v1
// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization
// @description     Send the access token as "Bearer <accessToken>".
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func run() error {
	_ = config.LoadDotenv()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := cfg.ValidateForAPI(); err != nil {
		return err
	}
	logger := logging.New(cfg.Log.Level, os.Stdout)

	// The avatar ceilings are the domain's own (FR-014, FR-015). No environment
	// setting overrides them, so the composition leaves the zero value and
	// appinterface.Config falls back to the documented contract ceilings rather than
	// widening or narrowing them from here. The same value is handed to the service
	// and to the handler, because the handler sizes the route's body limit from the
	// very ceiling the use case enforces.
	userConfig := userappinterface.Config{}

	// The shared request-size ceiling wraps the body before routing, so a route
	// cannot lift it: if it sits below what an avatar upload needs, every upload is
	// refused by the pipeline first and the operator is told nothing about the
	// setting to change. The composition root is the only place that sees both
	// numbers, so it refuses to start here — before it opens a database, runs a
	// migration or binds a port (FR-019, FR-020).
	//
	// The figure comes from the module that owns the route, so there is one owner of
	// the number rather than a literal copied into the shared layer, which
	// Constitution I forbids from importing a module (research D2, plan.md
	// Complexity Tracking). The guard is pure, so it runs before any wiring without
	// a cost and each of its branches is unit tested in the module's own package.
	if err := userhttp.RequireAvatarUploadCeiling(
		cfg.MaxBodyBytes,
		userhttp.AvatarUploadCeiling(userConfig.AvatarMaxBytesOrDefault()),
		cfg.Media.IsConfigured(),
	); err != nil {
		return err
	}

	// The same coupling for the order delivery routes (specs/019-order-delivery):
	// dispatching a paid order accepts up to five 2 MiB evidence photos, so its
	// route ceiling is far above the avatar's and the shared pipeline ceiling has to
	// leave room for it too. The figure comes from the order module that owns the
	// route, so the guard cannot drift from the limit the route really installs
	// (FR-006, FR-009; research D4). Like the avatar guard, it runs before the
	// composition opens anything, and it stays silent when media is unconfigured,
	// because no evidence photo can be stored then anyway.
	if err := orderhttp.RequireDeliveryEvidenceUploadCeiling(
		cfg.MaxBodyBytes,
		orderhttp.DeliveryEvidenceUploadCeiling(),
		cfg.Media.IsConfigured(),
	); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := database.New(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	runner, err := migrate.New(cfg.Database.URL, cfg.Migrations.LockTimeout, logger)
	if err != nil {
		return err
	}
	defer func() { _ = runner.Close() }()

	if cfg.Migrations.AutoApply {
		if err := runner.Up(ctx); err != nil {
			return err
		}
	} else {
		logger.Info("skipping automatic database migrations (MIGRATIONS_AUTO_APPLY=false)")
	}
	db.SetReady(true)

	redisCache, err := cache.New(ctx, cfg.Redis)
	if err != nil {
		return err
	}
	defer func() { _ = redisCache.Close() }()

	auditWriter := audit.NewWriter(
		audit.NewRepository(db.Pool),
		logger,
		cfg.Audit.QueueSize,
		cfg.Audit.MaxRetries,
		1,
	)
	auditWriter.Start(ctx)
	auditorAdapter := auditor.New(auditWriter)

	authUsers := postgres.NewUserRepository(db.Pool)
	authService := implement.New(implement.Service{
		Users:         authUsers,
		Sessions:      postgres.NewSessionRepository(db.Pool),
		Resets:        postgres.NewResetRepository(db.Pool),
		Registration:  authredis.NewRegistrationStore(redisCache, token.Hasher{}, cfg.Auth.OTPMaxAttempts, cfg.Auth.OTPTTL, cfg.Auth.OTPBlockTTL, cfg.Auth.OTPResendCooldown, cfg.Auth.PendingRegistrationTTL),
		ResetOTP:      authredis.NewPasswordResetOTPStore(redisCache, token.Hasher{}, cfg.Auth.OTPMaxAttempts, cfg.Auth.OTPTTL, cfg.Auth.OTPBlockTTL, cfg.Auth.OTPResendCooldown),
		Blacklist:     authredis.NewBlacklistStore(redisCache),
		Guard:         authredis.NewLoginGuard(redisCache, cfg.Auth.LoginMaxFailures, cfg.Auth.LoginLockoutTTL, cfg.Auth.LoginLockoutTTL),
		Hasher:        token.Hasher{},
		Access:        token.NewAccessIssuer(cfg.Auth.JWTSecret, cfg.Auth.AccessTokenTTL),
		RefreshTokens: token.Generator{},
		Email:         email.NewSender(cfg.Auth, logger),
		Audit:         auditorAdapter,
		Tx:            db,
		// The composition's own structured logger, so the classified diagnostic a
		// failed message delivery leaves carries the request correlation id the
		// rest of the service logs with (Constitution VI).
		Logger: logger,
		Config: implement.Config{
			RefreshTokenTTL:        cfg.Auth.RefreshTokenTTL,
			PasswordResetTTL:       cfg.Auth.PasswordResetTTL,
			PendingRegistrationTTL: cfg.Auth.PendingRegistrationTTL,
			OTPResendCooldown:      cfg.Auth.OTPResendCooldown,
			OTPTTL:                 cfg.Auth.OTPTTL,
			AppName:                cfg.AppName,
			SupportEmail:           cfg.Auth.AdminEmail,
		},
	})

	authHandler := authhttp.New(authService, auditorAdapter, logger)
	authHooks := authHandler.AuthHooks()

	// Module 02 (user). The administrative reference data is served directly from
	// the Divisions port: the dataset is embedded in the binary, so the answers
	// need no use case and no account. The /users group joins this composition
	// with the module's repositories, media store and use cases.
	//
	// One Divisions adapter serves both consumers. The reference-data handler reads
	// it directly and the use cases reach it through the port, so there is a single
	// place that knows how the embedded dataset is ordered and validated.
	userDivisions := useradministrative.New()
	userDivisionsHandler := userhttp.NewDivisionsHandler(userDivisions, logger)

	// The media store is the real adapter in every configuration, never a nil
	// stand-in and never a reject-all placeholder. MediaConfig is deliberately kept
	// out of ValidateForAPI so migrate and hash-password stay runnable without provider
	// credentials, which means this service can legitimately start with none — and
	// it must still start. The fail-closed behaviour therefore lives in the adapter
	// (media.requireCredentials, reached through its named NewWithDefaults
	// constructor): without credentials every provider call is refused with the
	// module's retryable media error, so avatar upload answers UNAVAILABLE and
	// nothing else is affected.
	//
	// The two alternatives were rejected deliberately. A nil store would survive
	// the profile reads, which never call the provider, and panic on the first
	// upload instead of answering it; a second "media disabled" implementation in
	// the composition would be a second answer to keep in step with the real one and
	// would need its own tests to prove it says the same thing. Refusing inside the
	// adapter keeps one implementation, one error and one place that knows the rule.
	//
	// The logger is the composition's own, so a provider failure carries the request
	// correlation the rest of the service logs with.
	userMediaStore := media.NewWithDefaults(cfg.Media, logger)
	if !cfg.Media.IsConfigured() {
		// Named, never valued: the keys are safe to log, the secrets behind them are
		// not (Constitution V, VI).
		//
		// The ceiling guard above stayed silent in this mode on purpose, so this line
		// carries the consequence an operator would otherwise have to work out: with
		// no upload possible, MAX_BODY_BYTES cannot make an avatar upload fail
		// (FR-021). Logged once, at startup.
		logger.Warn("media credentials are absent: avatar upload answers USER_MEDIA_UNAVAILABLE, every other endpoint is unaffected, and MAX_BODY_BYTES is not checked against the avatar ceiling",
			slog.String("mediaConfigKeys", "MEDIA_CLOUD_NAME, MEDIA_API_KEY, MEDIA_API_SECRET"))
	}

	// The module reuses the foundation audit writer the auth module already writes
	// through: one queue, one retry policy, one shutdown. A second writer would be a
	// second queue competing for the same rows.
	userService := userimplement.New(userimplement.Service{
		Profiles:  userpostgres.NewProfileRepository(db.Pool),
		Addresses: userpostgres.NewAddressRepository(db.Pool),
		// Directory answers the admin dashboard's narrow customer read model,
		// separate from the audited operator lookup (specs/017-admin-dashboard
		// research D8).
		Directory: userpostgres.NewDirectoryRepository(db.Pool),
		Divisions: userDivisions,
		Tx:        db,
		Audit:     userauditor.New(auditWriter),
		Media:     userMediaStore,
		Config:    userConfig,
		Mapper:    usermapper.New(userDivisions),
	})

	// *userimplement.Service satisfies internal/contracts.CustomerLookupService
	// directly, so the same instance is what another module would be handed here —
	// no adapter, and no second lookup that could answer differently from the route
	// (docs/system-design/contract-purity.md, research D8).
	userHandler := userhttp.New(userService, userConfig, logger)

	// Module 03 (category). The catalogue is read by customers and maintained by
	// an administrator, so the module has two route groups: the public
	// /categories group, which needs no session, and the /admin/categories group,
	// which carries the administrator role guard. Both are guarded by the same
	// foundation auth hooks the other modules use, so a role denial is audited by
	// the hook's OnDenied exactly as module 01 audits its own.
	//
	// The module reuses the foundation audit writer the auth and user modules
	// already write through: one queue, one retry policy, one shutdown.
	categoryRepository := categorypostgres.NewCategoryRepository(db.Pool)
	categoryService := categoryimplement.New(categoryimplement.Service{
		Categories: categoryRepository,
		Audit:      categoryauditor.New(auditWriter),
		Mapper:     categorymapper.New(),
	})
	categoryHandler := categoryhttp.New(categoryService, logger)

	// Module 04 (product). The catalogue is read by customers and maintained by an
	// administrator, so the module has two route groups: the public /products
	// group, which needs no session, and the /admin/products group, which carries
	// the administrator role guard.
	//
	// The public reads filter on the category's display state, which module 03
	// owns, so the composition wires the cross-module contract over module 03's own
	// repository rather than letting module 04 read module 03's table (research D1,
	// Constitution I). The picture use cases reuse the shared media store the user
	// module already reached, and the database owns their transaction boundary
	// (research D6). The module reuses the foundation audit writer one more time:
	// one queue, one retry policy, one shutdown.
	productConfig := productappinterface.Config{}
	productRepository := productpostgres.NewProductRepository(db.Pool)
	variantRepository := productpostgres.NewVariantRepository(db.Pool)
	// The inventory repository is built before the product service because the
	// product detail reads each variant's stock status through module 05's
	// availability contract (research D10, Constitution I).
	inventoryRepository := inventorypostgres.NewInventoryRepository(db.Pool)
	productService := productimplement.New(productimplement.Service{
		Products:     productRepository,
		Variants:     variantRepository,
		Visibility:   categoryvisibility.New(categoryRepository),
		Availability: inventoryavailability.New(inventoryRepository, wallClock{}),
		Audit:        productauditor.New(auditWriter),
		Media:        userMediaStore,
		Tx:           db,
		Config:       productConfig,
		Mapper:       productmapper.New(),
	})
	productHandler := producthttp.New(productService, productConfig, logger)
	showcaseRepository := showcasepostgres.Repository{Pool: db.Pool}
	showcaseHandler := showcasehttp.New(showcaseimplement.Service{Documents: showcaseRepository, Assets: showcaseRepository, Media: userMediaStore}, logger, auditWriter, cfg.Media.CloudName)

	// Module 05 (inventory). One administrator group, /admin/inventory, carries
	// the administrator role guard. The module depends on module 04 through the
	// two cross-module contracts: the variant-keyed availability signal it sends
	// when stock crosses zero and the existence question a read or a decrease must
	// ask. Both are answered by module 04's own adapter, supplied here, so
	// inventory never imports product's internals (research D4, Constitution I).
	// The module reuses the foundation audit writer one more time: one queue, one
	// retry policy, one shutdown.
	//
	// The wall clock is the one seam that makes the hold window and the sweep
	// testable; the manual operations only stamp rows with it (research D15).
	productAvailability := productavailability.New(productService, variantRepository)
	inventoryService := inventoryimplement.New(inventoryimplement.Service{
		Inventory:    inventoryRepository,
		Lookup:       productAvailability,
		Availability: productAvailability,
		Tx:           db,
		Clock:        wallClock{},
		Audit:        inventoryauditor.New(auditWriter),
		Mapper:       inventorymapper.New(),
	})
	inventoryHandler := inventoryhttp.New(inventoryService, logger)

	// The hold sweeper releases every hold whose 60-minute window has
	// passed. It is the only thing that frees goods for a product nobody touches
	// again, and it carries no business rule: it calls the expire use case every
	// interval and stops on the same context the rest of the composition shares
	// (research D6). The wall clock the use cases read is the one above, so the
	// sweeper and the availability sum agree on what has expired (research D15).
	inventorySweeper := inventoryworker.New(inventoryService, logger)

	// Module 06 (cart). One customer group, /cart, carries the session guard and
	// no cart identifier: the owner is the session, so a client never names a cart
	// (research D7, FR-010). The module consumes module 04's product facts and
	// module 05's availability through the two cross-module contracts, each
	// supplied by the providing module's own adapter here, so the cart never
	// imports another module's internals (research D1, D2, D13, Constitution I).
	// The cart checks availability but never holds stock (FR-011, research D12).
	cartRepository := cartpostgres.NewCartRepository(db.Pool)
	cartService := cartimplement.New(cartimplement.Service{
		Carts:        cartRepository,
		Variants:     productcatalog.New(variantRepository),
		Availability: inventoryavailability.New(inventoryRepository, wallClock{}),
		Tx:           db,
		Clock:        wallClock{},
		Mapper:       cartmapper.New(),
	})
	cartHandler := carthttp.New(cartService, logger)

	// Module 07 (order). One customer group, /orders, carries the session guard
	// and no owner identifier: the owner is the session, so a client never names
	// an order's owner (FR-020). The checkout use case reaches five other modules
	// only through internal/contracts, each supplied by the providing module's own
	// adapter here, so the order never imports another module's internals
	// (research D1, D2, D4, D7, Constitution I). The reservation adapter is the
	// contract feature 007 withheld until this consumer existed (its D1), and the
	// customer lookup reuses the user module's own service instance rather than a
	// second lookup that could answer differently.
	// The order notifier sends the module's emails through the shared mailer: the
	// artist's confirmation-needed note and the customer's status-change note.
	// Sending is best-effort (the adapter logs a failure and swallows it), so
	// email can never fail an order operation (FR-019 to FR-021, research D9). The
	// mailer reads the same SMTP settings module 01 uses and falls back to a
	// logging sender when no host is configured, so a developer needs no SMTP sink.
	orderSender := mailer.NewSender(cfg.Auth.SMTPHost, cfg.Auth.SMTPPort,
		cfg.Auth.SMTPUsername, cfg.Auth.SMTPPassword, cfg.Auth.SMTPFrom, logger)
	orderNotifier := ordernotifier.New(orderSender, logger)

	// The order SSE hub is the shared live-event fan-out the order's stream
	// handlers subscribe to (specs/020-order-sse-stream). It is in-process and
	// live-only: a slow subscriber's events are dropped, and a reconnecting
	// client recovers through REST.
	orderHub := sse.New(logger)
	orderEvents := orderssepublisher.New(orderHub)

	orderRepository := orderpostgres.NewOrderRepository(db.Pool)
	orderService := orderimplement.New(orderimplement.Service{
		Orders:       orderRepository,
		Carts:        cartcheckout.New(cartRepository),
		Variants:     productcatalog.New(variantRepository),
		Availability: inventoryavailability.New(inventoryRepository, wallClock{}),
		Reservations: inventoryreservation.New(inventoryService),
		Customers:    userService,
		Accounts:     authaccount.New(authUsers),
		Tx:           db,
		Clock:        wallClock{},
		Audit:        orderauditor.New(auditWriter),
		Notifier:     orderNotifier,
		Events:       orderEvents,
		// The order module stores its delivery evidence through the same shared
		// media store the user and product modules already use, so there is one
		// Cloudinary adapter and one credential set (feature 019 FR-009, FR-010,
		// research D4).
		Media: userMediaStore,
		// Cancellations is set a few lines below, once module 08's use cases
		// exist: the payment service is built from this order service (through
		// the OrderPayment adapter) while this order service is built before it,
		// so the real PaymentCancellation adapter is assigned after both are
		// constructed (research D9).
		ArtistEmail:  cfg.Auth.AdminEmail,
		AppName:      cfg.AppName,
		FrontendURL:  cfg.FrontendURL,
		SupportEmail: cfg.Auth.AdminEmail,
		Mapper:       ordermapper.New(),
	})
	orderHandler := orderhttp.New(orderService, logger).SetStreams(orderHub)

	// Module 08 (payment). One customer sub-resource,
	// /orders/{orderId}/payment, carries the session guard and no owner identifier:
	// the owner is the session, so a client never names whose order is being paid
	// (FR-003, FR-017). The module reads an order only through the OrderPayment
	// contract, supplied here by module 07's own adapter, and creates its link
	// through the PayOS client — or the log-only provider when the credentials are
	// empty, so every non-provider path still runs (research D5, D11). The module
	// reuses the foundation audit writer one more time: one queue, one retry
	// policy, one shutdown.
	//
	// The provider call and the write run inside the payment's own transaction, so
	// a provider refusal rolls the row back and the order is untouched (FR-006).
	orderPaymentAdapter := orderpayment.New(orderRepository, orderService)
	paymentService := paymentimplement.New(paymentimplement.Service{
		Payments:  paymentpostgres.NewPaymentRepository(db.Pool),
		Orders:    orderPaymentAdapter,
		Provider:  paymentpayos.NewProvider(cfg.Payment, nil, logger),
		Tx:        db,
		Clock:     wallClock{},
		Audit:     paymentauditor.New(auditWriter),
		Mapper:    paymentmapper.New(),
		ReturnURL: cfg.Payment.ReturnURL,
		CancelURL: cfg.Payment.CancelURL,
		Logger:    logger,
	})
	// The category hide guard (specs/016-hide-guard, research D1-D4). The three
	// guard dependencies are assigned here, not in the category service's
	// literal, because the category service is built before the product, cart
	// and order repositories it guards through exist. Each adapter answers one
	// cross-module question over its own module's repository, so the category
	// never reads another module's tables (Constitution I); the database owns
	// the guarded hide's transaction boundary (research D3).
	categoryService.Tx = db
	categoryService.Orders = orderhideguard.New(orderRepository)
	categoryService.Variants = producthideguard.New(productRepository)
	categoryService.Carts = carthideguard.New(cartRepository)

	// The variant hide guard (specs/016-hide-guard US2, research D1-D4). The
	// product service gains the pending-order check and the cart cleanup the
	// same way the category service did above: each adapter answers one
	// cross-module question over its own module's repository, so the product
	// never reads another module's tables (Constitution I); the database owns
	// the guarded hide's transaction boundary (research D3).
	productService.Orders = orderhideguard.New(orderRepository)
	productService.Carts = carthideguard.New(cartRepository)

	// The order module now gets module 08's real PaymentCancellation adapter, so a
	// customer's CancelMine and the expiry sweep both ask the payment module to
	// cancel the order's provider link after the order's transaction commits,
	// best-effort (FR-015, FR-016, research D9). It is assigned here, not in the
	// order service's literal, because the payment service is built from the order
	// service (through its OrderPayment adapter).
	orderService.Cancellations = paymentcancel.New(paymentService)
	paymentHandler := paymenthttp.New(paymentService, logger)

	// The order sweeper runs the module's two background sweeps on one tick,
	// both idempotent: it cancels every awaiting-payment order whose 60-minute
	// hold window has passed and returns its goods, so an unpaid order cannot
	// hold stock forever, and it completes every delivered order past its
	// five-day confirmation window with no acting account, so a delivered order
	// the customer never confirms cannot rest forever. It is the project's second
	// sweeper, mirroring module 05's: it carries no business rule, calls each use
	// case every interval independently so one failing sweep cannot stop the
	// other, and stops on the same context the rest of the composition shares
	// (FR-012, FR-013, research D6).
	orderSweeper := orderworker.New(orderService, logger)

	// Module 16 (admin). The dashboard is a read-only orchestrator: it owns no
	// table and reaches each owning module only through the read contracts in
	// internal/contracts, supplied here by each module's own adapter
	// (Constitution I, FR-028). The shop timezone is loaded once and validated at
	// startup, so every calendar boundary the endpoint reports is the operator's
	// own while storage stays UTC (FR-007). The module reuses the foundation audit
	// writer one more time: one queue, one retry policy, one shutdown.
	shopLocation, err := time.LoadLocation(cfg.ShopTimezone)
	if err != nil {
		return err
	}
	orderService.Location = shopLocation
	adminService := adminimplement.New(adminimplement.Service{
		// One read per section: the order module answers the revenue/order KPIs,
		// the daily trend, the category breakdown and the newest orders.
		Orders: orderstatistics.New(orderRepository),
		// The user service implements the customer contract directly, so the
		// dashboard reuses the same instance the rest of the service uses.
		Customers: userService,
		// The inventory adapter reads through the module's own clock, so the
		// dashboard and the hold window agree on what has expired.
		Inventory: inventorystatistics.New(inventoryRepository, wallClock{}),
		// The product adapter answers the DISCONTINUED subset without the admin
		// reading module 04's table.
		Variants: variantstate.New(variantRepository),
		Clock:    wallClock{},
		Auditor:  adminauditor.New(auditWriter),
		Config:   adminappinterface.Config{Location: shopLocation},
		Mapper:   adminmapper.New(),
	})
	adminHandler := adminhttp.New(adminService, logger)

	// The interactive API reference is opt-in: the composition hands the shared
	// server a handler only when the feature is enabled, so a production start
	// leaves /swagger unregistered. The generated specification in docs/swagger
	// is the same document served here.
	var swaggerHandler http.Handler
	if cfg.Swagger.Enabled {
		swaggerHandler = httpSwagger.WrapHandler
	}

	router := httpserver.NewRouter(httpserver.Dependencies{
		Config:  cfg,
		Logger:  logger,
		DB:      db,
		Cache:   redisCache,
		Version: runner.Version,
		Auth:    authHooks,
		Swagger: swaggerHandler,
		Mount: func(r chi.Router) {
			r.Mount("/auth", authHandler.Router(cfg.Auth))
			r.Mount("/divisions", userDivisionsHandler.Router(authHooks))
			// The /users group carries the module's own rate limits and the session
			// guard its routes need; the static /me segment is resolved by chi ahead
			// of the /{userId} parameter inside it.
			r.Mount("/users", userHandler.Router(cfg.User, authHooks))
			// The catalogue: the public read carries no session, and the
			// /admin/categories group is addressed by identifier behind the
			// administrator role guard (research D7).
			r.Mount("/categories", categoryHandler.Router(authHooks))
			r.Mount("/admin/categories", categoryHandler.AdminRouter(authHooks))
			// The public catalogue: one entry per product with its lowest on-sale
			// variant price and default image, in a category the operator has left
			// on display, addressed by code. No session is required (FR-001). The
			// /admin/products group is addressed by identifier behind the
			// administrator role guard; its variants are their own sub-resource
			// (FR-012, FR-015).
			r.Mount("/products", productHandler.Router(authHooks))
			r.Mount("/showcase", showcaseHandler.Router())
			r.Mount("/admin/showcase", showcaseHandler.AdminRouter(authHooks))
			r.Mount("/admin/products", productHandler.AdminRouter(authHooks))
			// The inventory administrator surface: one variant's stock and its
			// manual operations, addressed by variant identifier behind the
			// administrator role guard (research D8).
			r.Mount("/admin/inventory", inventoryHandler.AdminRouter(authHooks))
			// The cart: the signed-in customer's singleton resource, addressed at
			// /cart with no identifier behind the session guard; lines are
			// addressed by their product identifier (research D7).
			r.Mount("/cart", cartHandler.Router(authHooks))
			// The order: checkout turns the session's cart into an order, so the
			// customer surface is addressed at /orders with no owner identifier
			// behind the session guard (research D10, FR-020).
			r.Mount("/orders", orderHandler.Router(authHooks))
			// The payment sub-resource: the customer starts (or reuses) and
			// reads the payment of their own order. It is mounted once, with the
			// order id in the Mount pattern; chi supports a path param there and
			// the handler reads it with chi.URLParam, so nothing is mounted at
			// /orders twice (plan.md "On the route mount").
			r.Mount("/orders/{orderId}/payment", paymentHandler.Router(authHooks))
			// The PayOS callback: public (no session), mounted under the API root
			// so the trust-proxy and rate-limit middleware apply. The provider is
			// not a user, so the module verifies the PayOS signature over the
			// exact body before trusting anything (FR-019, research D10).
			r.Mount("/payments/payos/webhook", paymentHandler.WebhookRouter())
			// The operator's order desk: every order, addressed by identifier
			// behind the administrator role guard, where ship and complete drive
			// the order's transitions and record each act (research D10, FR-023).
			r.Mount("/admin/orders", orderHandler.AdminRouter(authHooks))
			// The operator's payment desk: every payment behind the
			// administrator role guard, where status=UNMATCHED is the queue of
			// payments whose confirmation could not be applied and need review
			// (FR-018, research D15).
			r.Mount("/admin/payments", paymentHandler.AdminRouter(authHooks))
			// The operator's dashboard: the whole shop in one read-only request,
			// behind the administrator role guard (FR-001). It owns no data; every
			// figure comes from the owning module's read adapter above (FR-028).
			r.Mount("/admin/dashboard", adminHandler.AdminRouter(authHooks))
		},
	})
	server := httpserver.New(cfg, logger, router)

	// The sweepers run beside the server and the audit writer, on the same
	// signal-derived context: a shutdown cancels them with everything else. They
	// block, so each gets its own goroutine.
	go inventorySweeper.Start(ctx)
	go orderSweeper.Start(ctx)

	errCh := make(chan error, 1)
	go func() { errCh <- server.Start() }()

	select {
	case <-ctx.Done():
		logger.Info("shutdown signal received")
	case err := <-errCh:
		if err != nil {
			return err
		}
	}
	// Cancel the shared context explicitly so the sweeper's loop is asked to stop
	// even when the server returned on its own rather than on a signal; stop is
	// idempotent with the deferred call.
	stop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", slog.Any("error", err))
	}
	auditWriter.Stop(shutdownCtx)
	inventorySweeper.Stop()
	orderSweeper.Stop()
	return nil
}

// wallClock is the production Clock the inventory module reads time through: the
// system's wall clock in UTC. Injecting it here is what lets the hold window and
// the sweep be driven by a deterministic clock in tests (research D15).
type wallClock struct{}

// Now returns the current instant in UTC.
func (wallClock) Now() time.Time { return time.Now().UTC() }
