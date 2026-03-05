package github

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

// PremiumUsageResponse from the billing premium request usage API
type PremiumUsageResponse struct {
	TimePeriod struct {
		Year  int `json:"year"`
		Month int `json:"month"`
	} `json:"timePeriod"`
	User       string             `json:"user"`
	UsageItems []PremiumUsageItem `json:"usageItems"`
}

// PremiumUsageItem represents a single premium request usage line
type PremiumUsageItem struct {
	Product          string  `json:"product"`
	SKU              string  `json:"sku"`
	Model            string  `json:"model"`
	UnitType         string  `json:"unitType"`
	PricePerUnit     float64 `json:"pricePerUnit"`
	GrossQuantity    float64 `json:"grossQuantity"`
	GrossAmount      float64 `json:"grossAmount"`
	DiscountQuantity float64 `json:"discountQuantity"`
	DiscountAmount   float64 `json:"discountAmount"`
	NetQuantity      float64 `json:"netQuantity"`
	NetAmount        float64 `json:"netAmount"`
}

// UsageSummaryResponse from the billing usage summary endpoint (public preview)
type UsageSummaryResponse struct {
	UsageItems []UsageSummaryItem `json:"usageItems"`
}

// UsageSummaryItem represents a usage summary line item
type UsageSummaryItem struct {
	Date             string  `json:"date"`
	Product          string  `json:"product"`
	SKU              string  `json:"sku"`
	Quantity         float64 `json:"quantity"`
	GrossQuantity    float64 `json:"grossQuantity"`
	UnitType         string  `json:"unitType"`
	PricePerUnit     float64 `json:"pricePerUnit"`
	GrossAmount      float64 `json:"grossAmount"`
	DiscountQuantity float64 `json:"discountQuantity"`
	DiscountAmount   float64 `json:"discountAmount"`
	NetQuantity      float64 `json:"netQuantity"`
	NetAmount        float64 `json:"netAmount"`
	OrganizationName string  `json:"organizationName"`
	RepositorySlug   string  `json:"repositorySlug"`
}

// UserOrg represents a user's organization membership
type UserOrg struct {
	Login string `json:"login"`
}

// OrgCopilotBilling represents org-level copilot billing
type OrgCopilotBilling struct {
	SeatBreakdown struct {
		Total               int `json:"total"`
		AddedThisCycle      int `json:"added_this_cycle"`
		PendingInvitation   int `json:"pending_invitation"`
		PendingCancellation int `json:"pending_cancellation"`
		ActiveThisCycle     int `json:"active_this_cycle"`
		InactiveThisCycle   int `json:"inactive_this_cycle"`
	} `json:"seat_breakdown"`
	SeatManagementSetting string `json:"seat_management_setting"`
	PublicCodeSuggestions string `json:"public_code_suggestions"`
	PlanType              string `json:"plan_type"`
}

// CopilotUsageSummary aggregates all usage information
type CopilotUsageSummary struct {
	Username       string
	PlanType       string
	PremiumUsed    int
	PremiumLimit   int
	PremiumPercent float64
	Overage        int
	IsOverage      bool
	ResetDate      time.Time
	DaysRemaining  int
	DailyBudget    float64
	Organizations  []OrgUsageSummary
	LastUpdated    time.Time
	Error          string
}

// OrgUsageSummary contains org-level usage info
type OrgUsageSummary struct {
	Name        string
	PlanType    string
	TotalSeats  int
	ActiveSeats int
}

// Client is the GitHub API client
type Client struct {
	token      string
	httpClient *http.Client
}

// NewClient creates a new GitHub API client
func NewClient(token string) *Client {
	return &Client{
		token: token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) doRequest(method, url string) ([]byte, int, error) {
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}

	return body, resp.StatusCode, nil
}

// GetUser gets the authenticated user info
func (c *Client) GetUser() (string, error) {
	body, status, err := c.doRequest("GET", "https://api.github.com/user")
	if err != nil {
		return "", err
	}
	if status != 200 {
		return "", fmt.Errorf("failed to get user: HTTP %d: %s", status, truncate(body, 200))
	}

	var user struct {
		Login string `json:"login"`
	}
	if err := json.Unmarshal(body, &user); err != nil {
		return "", err
	}
	return user.Login, nil
}

// GetUserOrgs gets the user's organizations
func (c *Client) GetUserOrgs() ([]UserOrg, error) {
	body, status, err := c.doRequest("GET", "https://api.github.com/user/orgs")
	if err != nil {
		return nil, err
	}
	if status != 200 {
		return nil, fmt.Errorf("failed to get orgs: HTTP %d", status)
	}

	var orgs []UserOrg
	if err := json.Unmarshal(body, &orgs); err != nil {
		return nil, err
	}
	return orgs, nil
}

// GetOrgCopilotBilling gets the copilot billing info for an org
func (c *Client) GetOrgCopilotBilling(org string) (*OrgCopilotBilling, error) {
	url := fmt.Sprintf("https://api.github.com/orgs/%s/copilot/billing", org)
	body, status, err := c.doRequest("GET", url)
	if err != nil {
		return nil, err
	}
	if status != 200 {
		return nil, fmt.Errorf("failed to get org copilot billing for %s: HTTP %d", org, status)
	}

	var billing OrgCopilotBilling
	if err := json.Unmarshal(body, &billing); err != nil {
		return nil, err
	}
	return &billing, nil
}

// GetCopilotUsageSummary fetches a comprehensive usage summary
func (c *Client) GetCopilotUsageSummary() (*CopilotUsageSummary, error) {
	summary := &CopilotUsageSummary{
		LastUpdated: time.Now(),
	}

	// Get username
	username, err := c.GetUser()
	if err != nil {
		summary.Error = fmt.Sprintf("Failed to get user: %v", err)
		log.Printf("[github] Failed to get user: %v", err)
		return summary, nil
	}
	summary.Username = username
	log.Printf("[github] Authenticated as: %s", username)

	// 1. Get premium request usage for current month (returns both usage and discount data)
	now := time.Now().UTC()
	usageData := c.getPremiumUsageData(username, now.Year(), int(now.Month()))
	summary.PremiumUsed = usageData.totalGross
	if usageData.billingError != "" {
		summary.Error = usageData.billingError
	}
	log.Printf("[github] Premium used this month: %d (gross=%d, discount=%d, net=%d)",
		usageData.totalGross, usageData.totalGross, usageData.totalDiscount, usageData.totalNet)

	// 2. Infer plan type from usage/discount data
	planType := c.inferPlanType(username, usageData)
	summary.PlanType = planType
	log.Printf("[github] Inferred plan type: %s", planType)

	// 3. Set premium limit based on plan
	summary.PremiumLimit = planLimit(planType)
	log.Printf("[github] Premium limit for plan %q: %d", planType, summary.PremiumLimit)

	// 4. Calculate percentage and overage
	if summary.PremiumLimit > 0 {
		summary.PremiumPercent = float64(summary.PremiumUsed) / float64(summary.PremiumLimit) * 100
		if summary.PremiumUsed > summary.PremiumLimit {
			summary.Overage = summary.PremiumUsed - summary.PremiumLimit
			summary.IsOverage = true
		}
	}

	// 5. Calculate reset date (1st of next month UTC)
	nextMonth := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, time.UTC)
	summary.ResetDate = nextMonth
	summary.DaysRemaining = int(time.Until(nextMonth).Hours() / 24)

	// 6. Calculate daily budget
	if summary.DaysRemaining > 0 && summary.PremiumLimit > 0 {
		remaining := summary.PremiumLimit - summary.PremiumUsed
		if remaining < 0 {
			remaining = 0
		}
		summary.DailyBudget = float64(remaining) / float64(summary.DaysRemaining)
	}

	// 7. Get org info
	orgs, err := c.GetUserOrgs()
	if err == nil {
		for _, org := range orgs {
			billing, err := c.GetOrgCopilotBilling(org.Login)
			if err != nil {
				log.Printf("[github] Failed to get org billing for %s: %v", org.Login, err)
				continue
			}
			orgSummary := OrgUsageSummary{
				Name:        org.Login,
				PlanType:    billing.PlanType,
				TotalSeats:  billing.SeatBreakdown.Total,
				ActiveSeats: billing.SeatBreakdown.ActiveThisCycle,
			}
			summary.Organizations = append(summary.Organizations, orgSummary)
		}
	} else {
		log.Printf("[github] Failed to get orgs: %v", err)
	}

	log.Printf("[github] Summary: plan=%s, used=%d/%d (%.1f%%), overage=%v",
		summary.PlanType, summary.PremiumUsed, summary.PremiumLimit, summary.PremiumPercent, summary.IsOverage)

	return summary, nil
}

// premiumUsageData holds the parsed premium usage totals
type premiumUsageData struct {
	totalGross    int
	totalDiscount int
	totalNet      int
	hasData       bool
	billingError  string // non-empty if all billing endpoints returned 403
}

// inferPlanType determines the user's plan from billing data.
// Logic: the discountQuantity tells us how many requests the plan's included
// allowance covers. If all requests are discounted (net=0), the allowance >= gross.
// We can infer the plan tier from the relationship between gross and known thresholds:
//   - Free: 50, Pro: 300, Pro+: 1500, Business: 300, Enterprise: 1000
//
// If net > 0, the user has exceeded their allowance, so: allowance = discount.
// If net == 0, we know allowance >= gross, so we pick the smallest tier that fits.
func (c *Client) inferPlanType(username string, data premiumUsageData) string {
	if !data.hasData {
		// No usage data available, try API endpoints for plan info
		return c.detectPlanTypeFromAPI(username)
	}

	// If there's net usage (overage), the discount tells us the exact allowance
	if data.totalNet > 0 {
		allowance := data.totalDiscount
		log.Printf("[github] User has overage (net=%d), discount=%d implies allowance=%d",
			data.totalNet, data.totalDiscount, allowance)
		return planFromAllowance(allowance)
	}

	// Net == 0: all usage is covered by the plan. The allowance >= gross.
	// Pick the smallest tier that could cover the gross usage.
	gross := data.totalGross
	log.Printf("[github] No overage (net=0), gross=%d — inferring smallest plan that fits", gross)

	if gross <= 50 {
		// Could be any plan, but if they have premium usage data at all,
		// they at least have some Copilot plan. Default to Pro.
		log.Printf("[github] gross <= 50, could be Free or higher; defaulting to individual (Pro)")
		return "individual"
	} else if gross <= 300 {
		// Could be Pro (300), Business (300), or higher
		log.Printf("[github] 50 < gross <= 300, could be Pro or higher; assuming individual (Pro)")
		return "individual"
	} else if gross <= 1000 {
		// Exceeds Pro (300) and Business (300) allowances, must be Pro+ (1500) or Enterprise (1000)
		log.Printf("[github] 300 < gross <= 1000, exceeds Pro allowance; assuming copilot_pro_plus")
		return "copilot_pro_plus"
	} else if gross <= 1500 {
		// Exceeds Enterprise (1000), must be Pro+ (1500)
		log.Printf("[github] 1000 < gross <= 1500, must be copilot_pro_plus")
		return "copilot_pro_plus"
	}

	// gross > 1500 with no overage? Shouldn't happen with known plans.
	log.Printf("[github] gross > 1500 with no overage — unusual, assuming copilot_pro_plus")
	return "copilot_pro_plus"
}

// planFromAllowance returns the plan type given the known allowance (discount quantity)
func planFromAllowance(allowance int) string {
	// Match to the closest known plan allowance
	switch {
	case allowance <= 50:
		return "free"
	case allowance <= 300:
		return "individual" // Pro or Business
	case allowance <= 1000:
		return "enterprise"
	case allowance <= 1500:
		return "copilot_pro_plus"
	default:
		return "copilot_pro_plus"
	}
}

// detectPlanTypeFromAPI tries API endpoints to determine plan (fallback when no usage data).
// Note: /users/{username}/copilot-seat always returns 404 for personal subscribers,
// so we skip it and only check org seat assignments.
func (c *Client) detectPlanTypeFromAPI(username string) string {
	// Check orgs for copilot seat assignment
	orgs, err := c.GetUserOrgs()
	if err == nil {
		for _, org := range orgs {
			seatURL := fmt.Sprintf("https://api.github.com/orgs/%s/members/%s/copilot", org.Login, username)
			body, status, err := c.doRequest("GET", seatURL)
			if err == nil && status == 200 {
				var seatInfo struct {
					PlanType string `json:"plan_type"`
				}
				if json.Unmarshal(body, &seatInfo) == nil && seatInfo.PlanType != "" {
					log.Printf("[github] org seat returned plan_type=%s", seatInfo.PlanType)
					return seatInfo.PlanType
				}
			}
		}
	}

	log.Printf("[github] Could not determine plan type, returning 'unknown'")
	return "unknown"
}

// getPremiumUsageData fetches the premium request usage for a specific month,
// returning gross, discount, and net totals for plan inference.
func (c *Client) getPremiumUsageData(username string, year, month int) premiumUsageData {
	result := premiumUsageData{}

	// Try 1: /users/{username}/settings/billing/premium_request/usage
	url := fmt.Sprintf("https://api.github.com/users/%s/settings/billing/premium_request/usage?year=%d&month=%d",
		username, year, month)
	body, status, err := c.doRequest("GET", url)
	log.Printf("[github] GET premium_request/usage -> status=%d, err=%v, bodyLen=%d", status, err, len(body))
	if err == nil && status == 200 {
		log.Printf("[github] Premium usage response: %s", truncate(body, 1500))

		var usageResp PremiumUsageResponse
		if err := json.Unmarshal(body, &usageResp); err != nil {
			log.Printf("[github] Failed to parse premium usage response: %v", err)
		} else {
			grossTotal := 0.0
			discountTotal := 0.0
			netTotal := 0.0
			for _, item := range usageResp.UsageItems {
				log.Printf("[github]   usage item: product=%s, sku=%s, model=%s, gross=%.1f, discount=%.1f, net=%.1f",
					item.Product, item.SKU, item.Model, item.GrossQuantity, item.DiscountQuantity, item.NetQuantity)
				grossTotal += item.GrossQuantity
				discountTotal += item.DiscountQuantity
				netTotal += item.NetQuantity
			}
			result.totalGross = int(grossTotal + 0.5)
			result.totalDiscount = int(discountTotal + 0.5)
			result.totalNet = int(netTotal + 0.5)
			result.hasData = true
			log.Printf("[github] Premium usage totals: gross=%d, discount=%d, net=%d",
				result.totalGross, result.totalDiscount, result.totalNet)
			return result
		}
	} else {
		log.Printf("[github] Premium usage returned HTTP %d: %s", status, truncate(body, 500))
	}

	got403Primary := (err == nil && status == 403)

	// Try 2: /users/{username}/settings/billing/usage/summary (public preview)
	url2 := fmt.Sprintf("https://api.github.com/users/%s/settings/billing/usage/summary?year=%d&month=%d",
		username, year, month)
	body2, status2, err2 := c.doRequest("GET", url2)
	log.Printf("[github] GET usage/summary -> status=%d, err=%v, bodyLen=%d", status2, err2, len(body2))
	if err2 == nil && status2 == 200 {
		log.Printf("[github] Usage summary response: %s", truncate(body2, 1500))

		var summaryResp UsageSummaryResponse
		if err := json.Unmarshal(body2, &summaryResp); err != nil {
			log.Printf("[github] Failed to parse usage summary response: %v", err)
		} else {
			grossTotal := 0.0
			discountTotal := 0.0
			netTotal := 0.0
			for _, item := range summaryResp.UsageItems {
				// Only count Copilot premium request items
				if strings.Contains(strings.ToLower(item.Product), "copilot") ||
					strings.Contains(strings.ToLower(item.SKU), "premium") {
					qty := item.GrossQuantity
					if qty == 0 {
						qty = item.Quantity
					}
					log.Printf("[github]   copilot summary item: sku=%s, gross=%.1f, discount=%.1f, net=%.1f",
						item.SKU, item.GrossQuantity, item.DiscountQuantity, item.NetQuantity)
					grossTotal += qty
					discountTotal += item.DiscountQuantity
					netTotal += item.NetQuantity
				}
			}
			if grossTotal > 0 {
				result.totalGross = int(grossTotal + 0.5)
				result.totalDiscount = int(discountTotal + 0.5)
				result.totalNet = int(netTotal + 0.5)
				result.hasData = true
				log.Printf("[github] Usage summary totals: gross=%d, discount=%d, net=%d",
					result.totalGross, result.totalDiscount, result.totalNet)
				return result
			}
		}
	} else {
		log.Printf("[github] Usage summary returned HTTP %d: %s", status2, truncate(body2, 500))
	}

	log.Printf("[github] Could not get premium usage from any endpoint")
	if got403Primary && (err2 == nil && status2 == 403) {
		result.billingError = "Billing API returned 403. Your token may lack the \"Plan\" (read) permission. Sign out and use a fine-grained PAT with that permission."
	}
	return result
}

// planLimit returns the premium request limit for a given plan type
func planLimit(planType string) int {
	switch planType {
	case "free":
		return 50
	case "individual", "copilot_pro":
		return 300
	case "copilot_pro_plus":
		return 1500
	case "business":
		return 300
	case "enterprise":
		return 1000
	default:
		return 300 // Default assumption
	}
}

// GetRateLimit checks the current rate limit status
func (c *Client) GetRateLimit() (remaining int, resetTime time.Time, err error) {
	body, status, err := c.doRequest("GET", "https://api.github.com/rate_limit")
	if err != nil {
		return 0, time.Time{}, err
	}
	if status != 200 {
		return 0, time.Time{}, fmt.Errorf("rate limit check failed: HTTP %d", status)
	}

	var result struct {
		Rate struct {
			Remaining int   `json:"remaining"`
			Reset     int64 `json:"reset"`
		} `json:"rate"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return 0, time.Time{}, err
	}

	return result.Rate.Remaining, time.Unix(result.Rate.Reset, 0), nil
}

// truncate truncates a byte slice to maxLen for logging
func truncate(b []byte, maxLen int) string {
	if len(b) <= maxLen {
		return string(b)
	}
	return string(b[:maxLen]) + "..."
}
