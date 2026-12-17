package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/acceptances"
	"app/handlers/agreementapprovals"
	"app/handlers/agreementdocuments"
	"app/handlers/agreements"
	"app/handlers/apitokens"
	"app/handlers/cancellations"
	"app/handlers/changerequests"
	"app/handlers/dealpayments"
	"app/handlers/deals"
	"app/handlers/developersignatures"
	"app/handlers/me"
	"app/handlers/milestoneapprovals"
	"app/handlers/milestoneevidence"
	"app/handlers/milestonereturns"
	"app/handlers/milestonesubmissions"
	"app/handlers/notificationcounts"
	"app/handlers/notifications"
	"app/handlers/ownersignatures"
	"app/handlers/paymentwebhooks"
	"app/handlers/properties"
	"app/handlers/propertydocuments"
	"app/handlers/propertyphotos"
	"app/handlers/propertyproposals"
	"app/handlers/proposals"
	"app/handlers/registrations"
	"app/handlers/rejections"
	"app/handlers/signedcopies"
	"app/handlers/signedcopyreports"
	"app/handlers/tokens"
	"app/handlers/wallets"
	"app/handlers/withdrawals"
)

func API(route *routing.Router, cfg *config.Config) {
	guest := route.Prefix("/auth").Middleware(middleware.ThrottlePerMinute(10))
	guest.Post("/register", registrations.Store)
	guest.Post("/login", tokens.Store)

	route.Post("/webhooks/payments/{gateway}", paymentwebhooks.Store)

	portal := route.Middleware(auth.Via(apitokens.User))
	portal.Get("/me", me.Show)
	portal.Delete("/auth/session", tokens.Destroy)

	portal.Get("/wallet", wallets.Show)

	portal.Get("/notifications", notifications.Index)
	portal.Patch("/notifications/{notification}", notifications.Update)
	portal.Get("/notifications/unread", notificationcounts.Show)
	portal.Delete("/notifications/unread", notificationcounts.Destroy)

	portal.Get("/properties", properties.Index)
	portal.Post("/properties", properties.Store)
	portal.Get("/properties/{property}", properties.Show)
	portal.Patch("/properties/{property}", properties.Update)
	portal.Post("/properties/{property}/photos", propertyphotos.Store)
	portal.Delete("/properties/{property}/photos/{photo}", propertyphotos.Destroy)
	portal.Post("/properties/{property}/documents", propertydocuments.Store)
	portal.Delete("/properties/{property}/documents/{document}", propertydocuments.Destroy)

	portal.Get("/proposals", proposals.Index)
	portal.Get("/properties/{property}/proposals", propertyproposals.Index)
	portal.Post("/properties/{property}/proposals", proposals.Store)
	portal.Get("/proposals/{proposal}", proposals.Show)
	portal.Put("/proposals/{proposal}", proposals.Update)
	portal.Post("/proposals/{proposal}/change-requests", changerequests.Store)
	portal.Post("/proposals/{proposal}/acceptance", acceptances.Store)
	portal.Post("/proposals/{proposal}/rejection", rejections.Store)
	portal.Post("/proposals/{proposal}/withdrawal", withdrawals.Store)

	portal.Get("/deals/{deal}", deals.Show)
	portal.Put("/deals/{deal}/agreement", agreements.Update)
	portal.Get("/deals/{deal}/agreement/document", agreementdocuments.Show)
	portal.Post("/deals/{deal}/agreement/approval", agreementapprovals.Store)
	portal.Post("/deals/{deal}/payments", dealpayments.Store)
	portal.Patch("/deals/{deal}/payments", dealpayments.Update)
	portal.Post("/deals/{deal}/signed-copies", signedcopies.Store)
	portal.Delete("/deals/{deal}/signed-copies/{document}", signedcopies.Destroy)
	portal.Post("/deals/{deal}/owner-signature", ownersignatures.Store)
	portal.Delete("/deals/{deal}/owner-signature", ownersignatures.Destroy)
	portal.Post("/deals/{deal}/signed-copy-report", signedcopyreports.Store)
	portal.Post("/deals/{deal}/developer-signature", developersignatures.Store)
	portal.Post("/deals/{deal}/cancellation", cancellations.Store)

	portal.Post("/milestones/{milestone}/evidence", milestoneevidence.Store)
	portal.Delete("/milestones/{milestone}/evidence/{file}", milestoneevidence.Destroy)
	portal.Post("/milestones/{milestone}/submission", milestonesubmissions.Store)
	portal.Post("/milestones/{milestone}/approval", milestoneapprovals.Store)
	portal.Post("/milestones/{milestone}/return", milestonereturns.Store)
}
