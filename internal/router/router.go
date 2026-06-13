package router

import (
	"mephi_go_hw/internal/handlers"
	"mephi_go_hw/internal/middleware"

	"github.com/gorilla/mux"
)

func NewRouter(
	jwtSecret string,
	authHandler *handlers.AuthHandler,
	accountHandler *handlers.AccountHandler,
	cardHandler *handlers.CardHandler,
	transactionHandler *handlers.TransactionHandler,
	creditHandler *handlers.CreditHandler,
	analyticsHandler *handlers.AnalyticsHandler,
) *mux.Router {
	r := mux.NewRouter()

	// Public routes
	r.HandleFunc("/register", authHandler.Register).Methods("POST")
	r.HandleFunc("/login", authHandler.Login).Methods("POST")

	// Protected routes
	authRouter := r.PathPrefix("/").Subrouter()
	authRouter.Use(middleware.AuthMiddleware(jwtSecret))

	// Account routes
	authRouter.HandleFunc("/accounts", accountHandler.CreateAccount).Methods("POST")
	authRouter.HandleFunc("/accounts/{id}", accountHandler.GetAccount).Methods("GET")
	authRouter.HandleFunc("/accounts/{account_id}/deposit", transactionHandler.Deposit).Methods("POST")
	authRouter.HandleFunc("/accounts/{account_id}/withdraw", transactionHandler.Withdraw).Methods("POST")
	authRouter.HandleFunc("/accounts/{account_id}/transactions", transactionHandler.GetTransactions).Methods("GET")
	authRouter.HandleFunc("/accounts/{account_id}/predict", analyticsHandler.PredictBalance).Methods("GET")

	// Card routes
	authRouter.HandleFunc("/accounts/{account_id}/cards", cardHandler.CreateCard).Methods("POST")
	authRouter.HandleFunc("/cards", cardHandler.GetCards).Methods("GET")

	// Transaction routes
	authRouter.HandleFunc("/transfer", transactionHandler.Transfer).Methods("POST")

	// Credit routes
	authRouter.HandleFunc("/credits", creditHandler.CreateCredit).Methods("POST")
	authRouter.HandleFunc("/credits/{credit_id}/schedule", creditHandler.GetPaymentSchedule).Methods("GET")

	// Analytics routes
	authRouter.HandleFunc("/analytics/monthly", analyticsHandler.GetMonthlyStats).Methods("GET")
	authRouter.HandleFunc("/analytics/credit-load", analyticsHandler.GetCreditLoad).Methods("GET")

	return r
}
