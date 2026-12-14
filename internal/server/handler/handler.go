package handler

import (
	"context"
	"fmt"
	"net/http"
	"stocks_calculator/internal/model"
	"time"
)

type (
	App interface {
		Login(ctx context.Context, data model.AuthModel) (*model.AuthResponse, error)
		CreateUser(ctx context.Context, data model.AuthModel) (*model.AuthResponse, error)
		RefreshToken(ctx context.Context, refToken string) (*model.Token, error)

		RemoveProfile(ctx context.Context, profile model.Profile, userId int) error
		CreateProfile(ctx context.Context, profile model.Profile, userId int) error
		GetProfiles(ctx context.Context, userId int) ([]model.Profile, error)
		SetDefaultProfile(ctx context.Context, profile model.Profile, userId int) error
		RenameProfile(ctx context.Context, profile model.RenameProfileBody, userId int) error

		GetGroups(ctx context.Context, userId int) ([]model.StockGroup, error)
		AddGroups(ctx context.Context, userId int, groups []model.StockGroup) error
		RemoveGroups(ctx context.Context, userId int, groups []model.StockGroup) error
		RenameGroup(ctx context.Context, userId int, group model.RenameStockGroupBody) error
		UpdateWeights(ctx context.Context, userId int, groups []model.StockGroup) error

		AddStocks(ctx context.Context, userId int, stocks []model.Stock) error
		RemoveStocks(ctx context.Context, userId int, stocks []model.Stock) error
		GetStocks(ctx context.Context, userId int) ([]model.Stock, error)
		FindStocks(ctx context.Context, userId int, names []string) ([]model.FoundStock, error)

		GetBondGroups(ctx context.Context, userId int) ([]model.BondGroup, error)
		AddBondGroups(ctx context.Context, userId int, groups []model.BondGroup) error
		RemoveBondGroups(ctx context.Context, userId int, groups []model.BondGroup) error
		RenameBondGroup(ctx context.Context, userId int, group model.RenameBondGroupBody) error
		UpdateBondWeights(ctx context.Context, userId int, groups []model.BondGroup) error

		AddBonds(ctx context.Context, userId int, bonds []model.BondOperation) error
		RemoveBonds(ctx context.Context, userId int, bonds []model.BondOperation) error
		GetBonds(ctx context.Context, userId int) ([]model.Bond, error)
		FindBonds(ctx context.Context, userId int, names []string) ([]model.FoundBond, error)
		GetBondCoupons(ctx context.Context, code string) (model.BondCouponsResponse, error)
		GetCurrencyRate(ctx context.Context, from, to string) (model.CurrencyRate, error)

		GetCryptoGroups(context.Context, int) ([]model.CryptoGroup, error)
		AddCryptoGroups(context.Context, int, []model.CryptoGroup) error
		RemoveCryptoGroups(context.Context, int, []model.CryptoGroup) error
		RenameCryptoGroup(context.Context, int, model.RenameCryptoGroupBody) error
		UpdateCryptoWeights(context.Context, int, []model.CryptoGroup) error
		GetCryptoAssets(context.Context, int) ([]model.CryptoAsset, error)
		UpdateCryptoAsset(context.Context, int, model.CryptoAssetUpdate) error
		BuyCrypto(context.Context, int, []model.CryptoOperation) error
		SellCrypto(context.Context, int, []model.CryptoOperation) error
		GetDepositTransactions(context.Context, int, model.TransactionCursor) ([]model.DepositTransaction, error)
		GetInsuranceTransactions(context.Context, int, model.TransactionCursor) ([]model.InsuranceTransaction, error)
		GetCryptoTransactions(context.Context, int, model.TransactionCursor) ([]model.CryptoTransaction, error)
		GetStockTransactions(context.Context, int, model.TransactionCursor) ([]model.StockTransaction, error)
		GetBondTransactions(context.Context, int, model.TransactionCursor) ([]model.BondTransaction, error)
		GetSnapshot(context.Context, int) (model.Snapshot, error)
		InstallSnapshot(context.Context, int, model.Snapshot) error

		PersonalAssetProfileContext(context.Context, int) (context.Context, error)
		GetDeposits(context.Context, int) ([]model.Deposit, error)
		AddDeposit(context.Context, int, model.Deposit) error
		UpdateDeposit(context.Context, int, model.DepositUpdate) error
		RemoveDeposit(context.Context, int, int64) error
		CloseDeposit(context.Context, int, model.DepositClose) error
		GetInsurances(context.Context, int) ([]model.Insurance, error)
		AddInsurance(context.Context, int, model.Insurance) error
		UpdateInsurance(context.Context, int, model.InsuranceUpdate) error
		RemoveInsurance(context.Context, int, int64) error
		CloseInsurance(context.Context, int, model.InsuranceClose) error
		GetCreditCards(context.Context, int) ([]model.CreditCard, error)
		AddCreditCard(context.Context, int, model.CreditCard) error
		UpdateCreditCard(context.Context, int, model.CreditCardUpdate) error
		RemoveCreditCard(context.Context, int, int64) error

		Rebalance(ctx context.Context, userId int, noSell bool, valueDiff float64) (model.StockRebalanceResponse, error)
		RebalanceBonds(ctx context.Context, userId int, noSell bool, valueDiff float64) (model.BondRebalanceResponse, error)
	}
	TokenManager interface {
		ExtractClaims(tokenStr string) (model.Claims, error)
	}

	handler struct {
		app App
		tm  TokenManager
	}
)

func NewHttpServer(app App, tm TokenManager, port int) *http.Server {
	h := handler{app: app, tm: tm}
	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: newRoutes(&h, h.accessTokenValidation, true),

		ReadTimeout:       5 * time.Second,
		ReadHeaderTimeout: 2 * time.Second,
		WriteTimeout:      40 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	return server
}

func newRoutes(h *handler, authorize func(http.HandlerFunc) http.HandlerFunc, accounts bool) http.Handler {
	mux := http.NewServeMux()
	if accounts {
		mux.HandleFunc("POST /login", h.login)
		mux.HandleFunc("POST /createuser", h.createUser)
		mux.HandleFunc("POST /reftoken", h.refreshToken)
	}

	//authorized endpoints
	mux.HandleFunc("GET /test", authorize(h.test))
	mux.HandleFunc("GET /getall", authorize(h.getAll))
	mux.HandleFunc("GET /getsnapshot", authorize(h.getSnapshot))
	mux.HandleFunc("POST /installsnapshot", authorize(h.installSnapshot))
	mux.HandleFunc("GET /getdeposittransactions", authorize(h.getDepositTransactions))
	mux.HandleFunc("GET /getinsurancetransactions", authorize(h.getInsuranceTransactions))
	mux.HandleFunc("GET /getcryptotransactions", authorize(h.getCryptoTransactions))
	mux.HandleFunc("GET /getstocktransactions", authorize(h.getStockTransactions))
	mux.HandleFunc("GET /getbondtransactions", authorize(h.getBondTransactions))
	mux.HandleFunc("DELETE /removeprofile", authorize(h.removeProfile))
	mux.HandleFunc("POST /createprofile", authorize(h.createProfile))
	mux.HandleFunc("GET /getprofiles", authorize(h.getProfiles))
	mux.HandleFunc("PATCH /setdefaultprofile", authorize(h.setDefaultProfile))
	mux.HandleFunc("PATCH /renameprofile", authorize(h.renameProfile))

	mux.HandleFunc("GET /getgroups", authorize(h.getGroups))
	mux.HandleFunc("POST /addgroups", authorize(h.addGroups))
	mux.HandleFunc("DELETE /removegroups", authorize(h.removeGroups))
	mux.HandleFunc("PATCH /renamegroup", authorize(h.renameGroup))
	mux.HandleFunc("PATCH /updateweights", authorize(h.updateWeights))

	mux.HandleFunc("POST /addstocks", authorize(h.addStocks))
	mux.HandleFunc("DELETE /removestocks", authorize(h.removeStocks))
	mux.HandleFunc("GET /getstocks", authorize(h.getStocks))
	mux.HandleFunc("POST /findstocks", authorize(h.findStocks))

	mux.HandleFunc("GET /getbondgroups", authorize(h.getBondGroups))
	mux.HandleFunc("POST /addbondgroups", authorize(h.addBondGroups))
	mux.HandleFunc("DELETE /removebondgroups", authorize(h.removeBondGroups))
	mux.HandleFunc("PATCH /renamebondgroup", authorize(h.renameBondGroup))
	mux.HandleFunc("PATCH /updatebondweights", authorize(h.updateBondWeights))

	mux.HandleFunc("POST /addbonds", authorize(h.addBonds))
	mux.HandleFunc("DELETE /removebonds", authorize(h.removeBonds))
	mux.HandleFunc("GET /getbonds", authorize(h.getBonds))
	mux.HandleFunc("POST /findbonds", authorize(h.findBonds))
	mux.HandleFunc("GET /bondcoupons", authorize(h.getBondCoupons))
	mux.HandleFunc("GET /currencyrate", authorize(h.getCurrencyRate))

	mux.HandleFunc("GET /getcryptogroups", authorize(h.getCryptoGroups))
	mux.HandleFunc("GET /getcryptoassets", authorize(h.getCryptoAssets))
	mux.HandleFunc("POST /addcryptogroups", authorize(h.addCryptoGroups))
	mux.HandleFunc("DELETE /removecryptogroups", authorize(h.removeCryptoGroups))
	mux.HandleFunc("PATCH /renamecryptogroup", authorize(h.renameCryptoGroup))
	mux.HandleFunc("PATCH /updatecryptoasset", authorize(h.updateCryptoAsset))
	mux.HandleFunc("PATCH /updatecryptoweights", authorize(h.updateCryptoWeights))
	mux.HandleFunc("POST /buycrypto", authorize(h.buyCrypto))
	mux.HandleFunc("DELETE /sellcrypto", authorize(h.sellCrypto))

	mux.HandleFunc("GET /getpersonalassets", authorize(h.getPersonalAssets))
	mux.HandleFunc("POST /adddeposit", authorize(h.addDeposit))
	mux.HandleFunc("PATCH /updatedeposit", authorize(h.updateDeposit))
	mux.HandleFunc("DELETE /removedeposit", authorize(h.removeDeposit))
	mux.HandleFunc("POST /closedeposit", authorize(h.closeDeposit))
	mux.HandleFunc("POST /addinsurance", authorize(h.addInsurance))
	mux.HandleFunc("PATCH /updateinsurance", authorize(h.updateInsurance))
	mux.HandleFunc("DELETE /removeinsurance", authorize(h.removeInsurance))
	mux.HandleFunc("POST /closeinsurance", authorize(h.closeInsurance))
	mux.HandleFunc("POST /addcreditcard", authorize(h.addCreditCard))
	mux.HandleFunc("PATCH /updatecreditcard", authorize(h.updateCreditCard))
	mux.HandleFunc("DELETE /removecreditcard", authorize(h.removeCreditCard))

	mux.HandleFunc("GET /rebalance", authorize(h.rebalance))
	mux.HandleFunc("GET /rebalancebonds", authorize(h.rebalanceBonds))

	if accounts {
		registerSwagger(mux)
	}
	return mux
}

// @Summary      Test
// @Description  Grant access token for valid refresh token
// @Router       /test [get]
// @Security BearerAuth
func (h *handler) test(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}
