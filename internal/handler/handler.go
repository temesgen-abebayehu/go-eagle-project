package handler

import (
	"log"

	"practice/internal/model"
	"practice/internal/security"
)

type Handler struct {
	svc            model.IUserService
	auth           model.IAuthService
	categorySvc    model.ICategoryService
	transactionSvc model.ITransactionService
	analyticsSvc   model.IAnalyticsService
	reportSvc      model.IReportService
	tokens         *security.TokenManager
	sessions       model.ISessionStore
	log            *log.Logger
}

func NewHandler(svc model.IUserService, auth model.IAuthService, categorySvc model.ICategoryService, transactionSvc model.ITransactionService, analyticsSvc model.IAnalyticsService, reportSvc model.IReportService, tokens *security.TokenManager, sessions model.ISessionStore, logger *log.Logger) *Handler {
	if logger == nil {
		logger = log.Default()
	}

	return &Handler{
		svc:            svc,
		auth:           auth,
		categorySvc:    categorySvc,
		transactionSvc: transactionSvc,
		analyticsSvc:   analyticsSvc,
		reportSvc:      reportSvc,
		tokens:         tokens,
		sessions:       sessions,
		log:            logger,
	}
}
