package controlresell

import (
	"context"
	"iter"
	"time"
)

// Subscription reads the seller's subscription.
func (s *MeService) Subscription(ctx context.Context) (*Subscription, error) {
	value, response, err := s.api.MeAPI.GetSubscription(ctx).Execute()
	return result(value, response, err)
}

// Update changes the given fields of the seller's settings.
func (s *MeService) Update(ctx context.Context, body MeUpdateRequest) (*Me, error) {
	value, response, err := s.api.MeAPI.UpdateMe(ctx).MeUpdateRequest(body).Execute()
	return result(value, response, err)
}

// CancelSubscription cancels the subscription at the end of the current period.
func (s *MeService) CancelSubscription(ctx context.Context, body SubscriptionCancellationRequest) (*Subscription, error) {
	value, response, err := s.api.MeAPI.CancelSubscription(ctx).SubscriptionCancellationRequest(body).Execute()
	return result(value, response, err)
}

// UndoSubscriptionCancellation undoes a pending cancellation of the subscription.
func (s *MeService) UndoSubscriptionCancellation(ctx context.Context) (*Subscription, error) {
	value, response, err := s.api.MeAPI.UndoSubscriptionCancellation(ctx).Execute()
	return result(value, response, err)
}

// PauseSubscription pauses the subscription.
func (s *MeService) PauseSubscription(ctx context.Context, body SubscriptionPauseRequest) (*Subscription, error) {
	value, response, err := s.api.MeAPI.PauseSubscription(ctx).SubscriptionPauseRequest(body).Execute()
	return result(value, response, err)
}

// ResumeSubscription resumes a paused subscription.
func (s *MeService) ResumeSubscription(ctx context.Context) (*Subscription, error) {
	value, response, err := s.api.MeAPI.ResumeSubscription(ctx).Execute()
	return result(value, response, err)
}

// Goals reads the seller's goals.
func (s *MeService) Goals(ctx context.Context) (*Goals, error) {
	value, response, err := s.api.MeAPI.GetGoals(ctx).Execute()
	return result(value, response, err)
}

// UpdateGoals changes the given goals of the seller.
func (s *MeService) UpdateGoals(ctx context.Context, body GoalsUpdateRequest) (*Goals, error) {
	value, response, err := s.api.MeAPI.UpdateGoals(ctx).GoalsUpdateRequest(body).Execute()
	return result(value, response, err)
}

// Delete deletes an account; name is the account's name, as a confirmation.
func (s *AccountsService) Delete(ctx context.Context, id, name string) error {
	response, err := s.api.AccountsAPI.DeleteAccount(ctx, id).Name(name).Execute()
	if err != nil {
		return convert(response, err)
	}
	return nil
}

// Unlock unlocks an account the seller locked.
func (s *AccountsService) Unlock(ctx context.Context, id string) error {
	response, err := s.api.AccountsAPI.UnlockAccount(ctx, id).Execute()
	if err != nil {
		return convert(response, err)
	}
	return nil
}

// LiftRestriction lifts the restriction ControlResell put on an account.
func (s *AccountsService) LiftRestriction(ctx context.Context, id string) error {
	response, err := s.api.AccountsAPI.LiftAccountRestriction(ctx, id).Execute()
	if err != nil {
		return convert(response, err)
	}
	return nil
}

// ClosetPromotion reads the closet promotion of an account.
func (s *AccountsService) ClosetPromotion(ctx context.Context, id string) (*ClosetPromotion, error) {
	value, response, err := s.api.AccountsAPI.GetClosetPromotion(ctx, id).Execute()
	return result(value, response, err)
}

// SetClosetPromotionAuto turns the automatic closet promotion of an account on or off.
func (s *AccountsService) SetClosetPromotionAuto(ctx context.Context, id string, body ClosetPromotionAutoRequest) (*ClosetPromotion, error) {
	value, response, err := s.api.AccountsAPI.SetClosetPromotionAuto(ctx, id).ClosetPromotionAutoRequest(body).Execute()
	return result(value, response, err)
}

// DeleteListing removes the item's listing from one marketplace account (a scheduled action).
func (s *ItemsService) DeleteListing(ctx context.Context, id int64, listingID string) (*ScheduledAction, error) {
	value, response, err := s.api.ItemsAPI.DeleteItemListing(ctx, id, listingID).Execute()
	return result(value, response, err)
}

// UpdateListings updates the item's listings on the given accounts. opts may set the Idempotency-Key.
func (s *ItemsService) UpdateListings(ctx context.Context, id int64, body UpdateListingsRequest, opts ...WriteOption) (*ScheduledAction, error) {
	value, response, err := s.api.ItemsAPI.UpdateItemListings(ctx, id).UpdateListingsRequest(body).IdempotencyKey(keyOf(opts)).Execute()
	return result(value, response, err)
}

// CancelAction cancels a scheduled action of the item. opts may set the Idempotency-Key.
func (s *ItemsService) CancelAction(ctx context.Context, id int64, body CancelActionRequest, opts ...WriteOption) (*CanceledAction, error) {
	value, response, err := s.api.ItemsAPI.CancelItemAction(ctx, id).CancelActionRequest(body).IdempotencyKey(keyOf(opts)).Execute()
	return result(value, response, err)
}

// UpdatePlatformListing changes the given fields of the item's listing on one platform (a PATCH).
func (s *ItemsService) UpdatePlatformListing(ctx context.Context, id int64, platform string, body PlatformListingUpdateRequest) (*PlatformListing, error) {
	value, response, err := s.api.ItemsAPI.UpdatePlatformListing(ctx, id, platform).PlatformListingUpdateRequest(body).Execute()
	return result(value, response, err)
}

// History reads one page of the history of an item.
func (s *ItemsService) History(ctx context.Context, id int64, params ListParams) (*ItemHistoryPage, error) {
	request := s.api.ItemsAPI.ListItemHistory(ctx, id)
	if params.Limit > 0 {
		request = request.Limit(params.Limit)
	}
	if params.Cursor != "" {
		request = request.Cursor(params.Cursor)
	}
	value, response, err := request.Execute()
	return result(value, response, err)
}

// AllHistory yields every entry of the history of an item, page after page (params.Cursor is ignored).
func (s *ItemsService) AllHistory(ctx context.Context, id int64, params ListParams) iter.Seq2[ItemHistoryEntry, error] {
	return paginate(func(cursor string) ([]ItemHistoryEntry, *string, error) {
		page, err := s.History(ctx, id, ListParams{Limit: params.Limit, Cursor: cursor})
		if err != nil {
			return nil, nil, err
		}
		return page.Data, page.NextCursor.Get(), nil
	})
}

// PriceEstimation reads the price estimation of an item.
func (s *ItemsService) PriceEstimation(ctx context.Context, id int64) (*ItemPriceEstimation, error) {
	value, response, err := s.api.ItemsAPI.GetItemPriceEstimation(ctx, id).Execute()
	return result(value, response, err)
}

// SimulatePriceEstimation estimates the price of an item under the given hypotheses (nothing is saved).
func (s *ItemsService) SimulatePriceEstimation(ctx context.Context, id int64, body ItemPriceSimulationRequest) (*ItemPriceEstimation, error) {
	value, response, err := s.api.ItemsAPI.SimulateItemPriceEstimation(ctx, id).ItemPriceSimulationRequest(body).Execute()
	return result(value, response, err)
}

// Analyze starts the AI analysis of an item. opts may set the Idempotency-Key.
func (s *ItemsService) Analyze(ctx context.Context, id int64, body ItemAnalysisRequest, opts ...WriteOption) (*ItemAnalysis, error) {
	value, response, err := s.api.ItemsAPI.AnalyzeItem(ctx, id).ItemAnalysisRequest(body).IdempotencyKey(keyOf(opts)).Execute()
	return result(value, response, err)
}

// Analysis reads the AI analysis of an item.
func (s *ItemsService) Analysis(ctx context.Context, id int64) (*ItemAnalysis, error) {
	value, response, err := s.api.ItemsAPI.GetItemAnalysis(ctx, id).Execute()
	return result(value, response, err)
}

// CreateFromPhotos starts the analysis of photos to create an item from them. opts may set the Idempotency-Key.
func (s *ItemsService) CreateFromPhotos(ctx context.Context, body ItemFromPhotosRequest, opts ...WriteOption) (*ItemAnalysis, error) {
	value, response, err := s.api.ItemsAPI.CreateItemFromPhotos(ctx).ItemFromPhotosRequest(body).IdempotencyKey(keyOf(opts)).Execute()
	return result(value, response, err)
}

// AIAnalysisSettings reads the seller's AI analysis settings.
func (s *ItemsService) AIAnalysisSettings(ctx context.Context) (*AiAnalysisSettings, error) {
	value, response, err := s.api.ItemsAPI.GetAiAnalysisSettings(ctx).Execute()
	return result(value, response, err)
}

// UpdateAIAnalysisSettings replaces the seller's AI analysis settings.
func (s *ItemsService) UpdateAIAnalysisSettings(ctx context.Context, body AiAnalysisSettingsUpdateRequest) (*AiAnalysisSettings, error) {
	value, response, err := s.api.ItemsAPI.UpdateAiAnalysisSettings(ctx).AiAnalysisSettingsUpdateRequest(body).Execute()
	return result(value, response, err)
}

// SimulatePurchasePrices shows what applying purchase prices to items would change (nothing is saved).
func (s *ItemsService) SimulatePurchasePrices(ctx context.Context, body PurchasePriceSimulationRequest) (*PurchasePriceSimulation, error) {
	value, response, err := s.api.ItemsAPI.SimulatePurchasePrices(ctx).PurchasePriceSimulationRequest(body).Execute()
	return result(value, response, err)
}

// ApplyPurchasePrices applies purchase prices to items. opts may set the Idempotency-Key.
func (s *ItemsService) ApplyPurchasePrices(ctx context.Context, body PurchasePriceApplicationRequest, opts ...WriteOption) (*PurchasePriceApplication, error) {
	value, response, err := s.api.ItemsAPI.ApplyPurchasePrices(ctx).PurchasePriceApplicationRequest(body).IdempotencyKey(keyOf(opts)).Execute()
	return result(value, response, err)
}

// Items reads the items a conversation is about.
func (s *ConversationsService) Items(ctx context.Context, id string) (*ConversationItemPage, error) {
	value, response, err := s.api.ConversationsAPI.ListConversationItems(ctx, id).Execute()
	return result(value, response, err)
}

// AnswerOffer accepts or rejects an offer of the buyer.
func (s *ConversationsService) AnswerOffer(ctx context.Context, id, offerID string, body AnswerOfferRequest) (*Message, error) {
	value, response, err := s.api.ConversationsAPI.AnswerOffer(ctx, id, offerID).AnswerOfferRequest(body).Execute()
	return result(value, response, err)
}

// SetAI turns the AI answers of a conversation on or off.
func (s *ConversationsService) SetAI(ctx context.Context, id string, body ConversationAiRequest) (*Conversation, error) {
	value, response, err := s.api.ConversationsAPI.SetConversationAi(ctx, id).ConversationAiRequest(body).Execute()
	return result(value, response, err)
}

// RequestShippingExtension asks for a shipping extension. opts may set the Idempotency-Key.
func (s *ConversationsService) RequestShippingExtension(ctx context.Context, id string, body ShippingExtensionRequest, opts ...WriteOption) (*ShippingExtension, error) {
	value, response, err := s.api.ConversationsAPI.RequestShippingExtension(ctx, id).ShippingExtensionRequest(body).IdempotencyKey(keyOf(opts)).Execute()
	return result(value, response, err)
}

// ShippingExtension reads the shipping extension of a conversation.
func (s *ConversationsService) ShippingExtension(ctx context.Context, id string) (*ShippingExtension, error) {
	value, response, err := s.api.ConversationsAPI.GetShippingExtension(ctx, id).Execute()
	return result(value, response, err)
}

// LabelSettings reads the seller's shipping label settings.
func (s *OrdersService) LabelSettings(ctx context.Context) (*LabelSettings, error) {
	value, response, err := s.api.OrdersAPI.GetLabelSettings(ctx).Execute()
	return result(value, response, err)
}

// UpdateLabelSettings replaces the shipping label settings.
func (s *OrdersService) UpdateLabelSettings(ctx context.Context, body LabelSettingsUpdateRequest) (*LabelSettings, error) {
	value, response, err := s.api.OrdersAPI.UpdateLabelSettings(ctx).LabelSettingsUpdateRequest(body).Execute()
	return result(value, response, err)
}

// MakeInvoice makes the invoice of an order. opts may set the Idempotency-Key.
func (s *OrdersService) MakeInvoice(ctx context.Context, id string, opts ...WriteOption) (*OrderInvoice, error) {
	value, response, err := s.api.OrdersAPI.MakeOrderInvoice(ctx, id).IdempotencyKey(keyOf(opts)).Execute()
	return result(value, response, err)
}

// Import imports a photo already on the web (its url) into the library. opts may set the Idempotency-Key.
func (s *FilesService) Import(ctx context.Context, body FileImportRequest, opts ...WriteOption) (*File, error) {
	value, response, err := s.api.FilesAPI.ImportFile(ctx).FileImportRequest(body).IdempotencyKey(keyOf(opts)).Execute()
	return result(value, response, err)
}

// NotificationsService reads and changes the seller's notification settings.
type NotificationsService struct{ api *APIClient }

// Settings reads the notification settings.
func (s *NotificationsService) Settings(ctx context.Context) (*NotificationSettings, error) {
	value, response, err := s.api.NotificationsAPI.GetNotificationSettings(ctx).Execute()
	return result(value, response, err)
}

// UpdateSettings changes the given settings (the ones left out are kept).
func (s *NotificationsService) UpdateSettings(ctx context.Context, body NotificationSettingsUpdateRequest) (*NotificationSettings, error) {
	value, response, err := s.api.NotificationsAPI.UpdateNotificationSettings(ctx).NotificationSettingsUpdateRequest(body).Execute()
	return result(value, response, err)
}

// SavedFiltersService manages the seller's saved item filters.
type SavedFiltersService struct{ api *APIClient }

// List reads one page of saved filters.
func (s *SavedFiltersService) List(ctx context.Context, params ListParams) (*SavedFilterPage, error) {
	request := s.api.SavedFiltersAPI.ListSavedFilters(ctx)
	if params.Limit > 0 {
		request = request.Limit(params.Limit)
	}
	if params.Cursor != "" {
		request = request.Cursor(params.Cursor)
	}
	value, response, err := request.Execute()
	return result(value, response, err)
}

// All yields every saved filter, page after page (params.Cursor is ignored).
func (s *SavedFiltersService) All(ctx context.Context, params ListParams) iter.Seq2[SavedFilter, error] {
	return paginate(func(cursor string) ([]SavedFilter, *string, error) {
		page, err := s.List(ctx, ListParams{Limit: params.Limit, Cursor: cursor})
		if err != nil {
			return nil, nil, err
		}
		return page.Data, page.NextCursor.Get(), nil
	})
}

// Create creates a saved filter. opts may set the Idempotency-Key.
func (s *SavedFiltersService) Create(ctx context.Context, body SavedFilterCreateRequest, opts ...WriteOption) (*SavedFilter, error) {
	value, response, err := s.api.SavedFiltersAPI.CreateSavedFilter(ctx).SavedFilterCreateRequest(body).IdempotencyKey(keyOf(opts)).Execute()
	return result(value, response, err)
}

// Update replaces a saved filter.
func (s *SavedFiltersService) Update(ctx context.Context, id string, body SavedFilterUpdateRequest) (*SavedFilter, error) {
	value, response, err := s.api.SavedFiltersAPI.UpdateSavedFilter(ctx, id).SavedFilterUpdateRequest(body).Execute()
	return result(value, response, err)
}

// Delete deletes a saved filter.
func (s *SavedFiltersService) Delete(ctx context.Context, id string) error {
	response, err := s.api.SavedFiltersAPI.DeleteSavedFilter(ctx, id).Execute()
	if err != nil {
		return convert(response, err)
	}
	return nil
}

// ActivityService reads the feed of what happened on the seller's accounts.
type ActivityService struct{ api *APIClient }

// ActivityListParams are the parameters of an activity list.
type ActivityListParams struct {
	ListParams
	// From keeps the events at or after this instant (inclusive); zero for no bound.
	From time.Time
	// To keeps the events before this instant (exclusive); zero for no bound.
	To time.Time
	// Kinds keeps some kinds of events; empty for all.
	Kinds []string
	// AccountID keeps the events of one marketplace account; empty for all.
	AccountID string
}

// List reads one page of the activity feed, the most recent first.
func (s *ActivityService) List(ctx context.Context, params ActivityListParams) (*ActivityPage, error) {
	request := s.api.ActivityAPI.ListActivity(ctx)
	if params.Limit > 0 {
		request = request.Limit(params.Limit)
	}
	if params.Cursor != "" {
		request = request.Cursor(params.Cursor)
	}
	if !params.From.IsZero() {
		request = request.From(params.From)
	}
	if !params.To.IsZero() {
		request = request.To(params.To)
	}
	if len(params.Kinds) > 0 {
		request = request.Kinds(params.Kinds)
	}
	if params.AccountID != "" {
		request = request.AccountId(params.AccountID)
	}
	value, response, err := request.Execute()
	return result(value, response, err)
}

// All yields every event of the feed, page after page, with the same filters (params.Cursor is ignored).
func (s *ActivityService) All(ctx context.Context, params ActivityListParams) iter.Seq2[ActivityEvent, error] {
	return paginate(func(cursor string) ([]ActivityEvent, *string, error) {
		page := params
		page.Cursor = cursor
		result, err := s.List(ctx, page)
		if err != nil {
			return nil, nil, err
		}
		return result.Data, result.NextCursor.Get(), nil
	})
}

// AIPhotosService manages the AI-generated photos.
type AIPhotosService struct{ api *APIClient }

// Offer reads what the seller's plan offers for AI photos.
func (s *AIPhotosService) Offer(ctx context.Context) (*AiPhotoOffer, error) {
	value, response, err := s.api.AiPhotosAPI.GetAiPhotoOffer(ctx).Execute()
	return result(value, response, err)
}

// Create asks for an AI photo. opts may set the Idempotency-Key.
func (s *AIPhotosService) Create(ctx context.Context, body AiPhotoCreateRequest, opts ...WriteOption) (*AiPhoto, error) {
	value, response, err := s.api.AiPhotosAPI.CreateAiPhoto(ctx).AiPhotoCreateRequest(body).IdempotencyKey(keyOf(opts)).Execute()
	return result(value, response, err)
}

// AIPhotoListParams are the parameters of an AI photo list.
type AIPhotoListParams struct {
	ListParams
	// ItemID keeps the AI photos of one item; 0 for all.
	ItemID int64
}

// List reads one page of AI photos.
func (s *AIPhotosService) List(ctx context.Context, params AIPhotoListParams) (*AiPhotoPage, error) {
	request := s.api.AiPhotosAPI.ListAiPhotos(ctx)
	if params.ItemID != 0 {
		request = request.ItemId(params.ItemID)
	}
	if params.Limit > 0 {
		request = request.Limit(params.Limit)
	}
	if params.Cursor != "" {
		request = request.Cursor(params.Cursor)
	}
	value, response, err := request.Execute()
	return result(value, response, err)
}

// All yields every AI photo, page after page, with the same filter (params.Cursor is ignored).
func (s *AIPhotosService) All(ctx context.Context, params AIPhotoListParams) iter.Seq2[AiPhoto, error] {
	return paginate(func(cursor string) ([]AiPhoto, *string, error) {
		page := params
		page.Cursor = cursor
		result, err := s.List(ctx, page)
		if err != nil {
			return nil, nil, err
		}
		return result.Data, result.NextCursor.Get(), nil
	})
}

// Get reads one AI photo.
func (s *AIPhotosService) Get(ctx context.Context, id string) (*AiPhoto, error) {
	value, response, err := s.api.AiPhotosAPI.GetAiPhoto(ctx, id).Execute()
	return result(value, response, err)
}

// Keep keeps an AI photo. opts may set the Idempotency-Key.
func (s *AIPhotosService) Keep(ctx context.Context, id string, opts ...WriteOption) (*AiPhoto, error) {
	value, response, err := s.api.AiPhotosAPI.KeepAiPhoto(ctx, id).IdempotencyKey(keyOf(opts)).Execute()
	return result(value, response, err)
}

// Discard discards an AI photo. opts may set the Idempotency-Key.
func (s *AIPhotosService) Discard(ctx context.Context, id string, opts ...WriteOption) (*AiPhoto, error) {
	value, response, err := s.api.AiPhotosAPI.DiscardAiPhoto(ctx, id).IdempotencyKey(keyOf(opts)).Execute()
	return result(value, response, err)
}

// Backgrounds reads one page of the backgrounds an AI republication can use.
func (s *AIPhotosService) Backgrounds(ctx context.Context, params ListParams) (*AiRepublicationBackgroundPage, error) {
	request := s.api.AiPhotosAPI.ListAiRepublicationBackgrounds(ctx)
	if params.Limit > 0 {
		request = request.Limit(params.Limit)
	}
	if params.Cursor != "" {
		request = request.Cursor(params.Cursor)
	}
	value, response, err := request.Execute()
	return result(value, response, err)
}

// AllBackgrounds yields every background, page after page (params.Cursor is ignored).
func (s *AIPhotosService) AllBackgrounds(ctx context.Context, params ListParams) iter.Seq2[AiRepublicationBackground, error] {
	return paginate(func(cursor string) ([]AiRepublicationBackground, *string, error) {
		page, err := s.Backgrounds(ctx, ListParams{Limit: params.Limit, Cursor: cursor})
		if err != nil {
			return nil, nil, err
		}
		return page.Data, page.NextCursor.Get(), nil
	})
}
