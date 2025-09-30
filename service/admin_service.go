package service

import (
	"context"
	"time"

	"ecom-api/domain"
	"ecom-api/repo"
)

type AdminService struct {
	UserRepo       repo.UserRepo
	OrderRepo      repo.OrderRepo
	ProductRepo    repo.ProductRepo
	ReviewRepo     repo.ReviewRepo
	NewsletterRepo repo.NewsletterRepo
	CouponRepo     repo.CouponRepo
}

func (s *AdminService) GetDashboardStats(ctx context.Context) (*domain.AdminDashboardStats, error) {
	stats := &domain.AdminDashboardStats{}

	// Get order stats
	orderStats, err := s.OrderRepo.GetOrderStats(ctx)
	if err != nil {
		return nil, err
	}
	stats.OrderStats = orderStats

	// Calculate total orders
	totalOrders := 0
	for _, count := range orderStats {
		totalOrders += count
	}
	stats.TotalOrders = totalOrders

	// Get total users count
	userFilters := repo.UserFilters{Limit: 1}
	totalUsers, err := s.UserRepo.Count(ctx, userFilters)
	if err != nil {
		return nil, err
	}
	stats.TotalUsers = totalUsers

	// Get total products count
	productFilters := repo.ProductFilters{Limit: 1}
	totalProducts, err := s.ProductRepo.Count(ctx, productFilters)
	if err != nil {
		return nil, err
	}
	stats.TotalProducts = totalProducts

	// Get revenue stats (last 30 days)
	revenue, err := s.getRevenueStats(ctx)
	if err != nil {
		return nil, err
	}
	stats.Revenue = revenue

	// Get recent orders
	recentOrderFilters := repo.OrderFilters{
		Limit:         10,
		SortBy:        "created_at",
		SortDirection: "desc",
	}
	recentOrders, err := s.OrderRepo.List(ctx, recentOrderFilters)
	if err != nil {
		return nil, err
	}
	stats.RecentOrders = recentOrders

	// Get top products (by order count)
	topProducts, err := s.getTopProducts(ctx, 10)
	if err != nil {
		return nil, err
	}
	stats.TopProducts = topProducts

	// Get review stats
	reviewStats, err := s.ReviewRepo.GetReviewStats(ctx)
	if err != nil {
		return nil, err
	}
	stats.ReviewStats = reviewStats

	// Get newsletter stats
	newsletterStats, err := s.NewsletterRepo.GetStats(ctx)
	if err != nil {
		return nil, err
	}
	stats.NewsletterStats = newsletterStats

	// Get coupon stats
	couponStats, err := s.CouponRepo.GetStats(ctx)
	if err != nil {
		return nil, err
	}
	stats.CouponStats = couponStats

	return stats, nil
}

func (s *AdminService) GetSalesAnalytics(ctx context.Context, period string) (*domain.SalesAnalytics, error) {
	analytics := &domain.SalesAnalytics{}

	// Define date range based on period
	var startDate, endDate time.Time
	now := time.Now()

	switch period {
	case "7days":
		startDate = now.AddDate(0, 0, -7)
		endDate = now
	case "30days":
		startDate = now.AddDate(0, 0, -30)
		endDate = now
	case "90days":
		startDate = now.AddDate(0, 0, -90)
		endDate = now
	case "1year":
		startDate = now.AddDate(-1, 0, 0)
		endDate = now
	default:
		startDate = now.AddDate(0, 0, -30) // Default to 30 days
		endDate = now
	}

	// Get daily sales data
	dailySales, err := s.getDailySales(ctx, startDate, endDate)
	if err != nil {
		return nil, err
	}
	analytics.DailySales = dailySales

	// Calculate total revenue and orders for the period
	totalRevenue := 0
	totalOrders := 0
	for _, sale := range dailySales {
		totalRevenue += sale.Revenue
		totalOrders += sale.OrderCount
	}
	analytics.TotalRevenue = totalRevenue
	analytics.TotalOrders = totalOrders

	// Get category sales
	categorySales, err := s.getCategorySales(ctx, startDate, endDate)
	if err != nil {
		return nil, err
	}
	analytics.CategorySales = categorySales

	// Get payment method stats
	paymentStats, err := s.getPaymentMethodStats(ctx, startDate, endDate)
	if err != nil {
		return nil, err
	}
	analytics.PaymentMethodStats = paymentStats

	return analytics, nil
}

func (s *AdminService) GetUserAnalytics(ctx context.Context) (*domain.UserAnalytics, error) {
	analytics := &domain.UserAnalytics{}

	// Get user registration stats (last 30 days)
	registrations, err := s.getUserRegistrations(ctx, 30)
	if err != nil {
		return nil, err
	}
	analytics.DailyRegistrations = registrations

	// Get user activity stats
	totalUsers, err := s.UserRepo.Count(ctx, repo.UserFilters{})
	if err != nil {
		return nil, err
	}
	analytics.TotalUsers = totalUsers

	// Get active users (users who placed orders in last 30 days)
	activeUsers, err := s.getActiveUsers(ctx, 30)
	if err != nil {
		return nil, err
	}
	analytics.ActiveUsers = activeUsers

	return analytics, nil
}

func (s *AdminService) GetInventoryReport(ctx context.Context) (*domain.InventoryReport, error) {
	report := &domain.InventoryReport{}

	// Get low stock products
	lowStockProducts, err := s.getLowStockProducts(ctx, 10) // Products with less than 10 in stock
	if err != nil {
		return nil, err
	}
	report.LowStockProducts = lowStockProducts

	// Get out of stock products
	outOfStockProducts, err := s.getOutOfStockProducts(ctx)
	if err != nil {
		return nil, err
	}
	report.OutOfStockProducts = outOfStockProducts

	return report, nil
}

// Helper methods for analytics

func (s *AdminService) getRevenueStats(ctx context.Context) (map[string]int, error) {
	// This would typically be a complex SQL query
	// For now, return a simple implementation
	revenue := make(map[string]int)

	// Get total revenue from confirmed orders in last 30 days
	startDate := time.Now().AddDate(0, 0, -30).Format("2006-01-02")
	filters := repo.OrderFilters{
		DateFrom: &startDate,
	}
	confirmed := "confirmed"
	filters.Status = &confirmed

	orders, err := s.OrderRepo.List(ctx, filters)
	if err != nil {
		return nil, err
	}

	total := 0
	for _, order := range orders {
		total += order.TotalCents
	}

	revenue["last_30_days"] = total
	return revenue, nil
}

func (s *AdminService) getTopProducts(ctx context.Context, limit int) ([]*domain.Product, error) {
	// This would typically involve complex aggregation
	// For now, return featured products as a placeholder
	return s.ProductRepo.FindFeatured(ctx, limit)
}

func (s *AdminService) getDailySales(ctx context.Context, startDate, endDate time.Time) ([]*domain.DailySale, error) {
	// Placeholder implementation
	// In a real implementation, this would aggregate orders by date
	var sales []*domain.DailySale

	for d := startDate; d.Before(endDate); d = d.AddDate(0, 0, 1) {
		sale := &domain.DailySale{
			Date:       d,
			Revenue:    0,
			OrderCount: 0,
		}
		sales = append(sales, sale)
	}

	return sales, nil
}

func (s *AdminService) getCategorySales(ctx context.Context, startDate, endDate time.Time) (map[string]int, error) {
	// Placeholder implementation
	return map[string]int{
		"Electronics": 50000,
		"Clothing":    30000,
		"Books":       20000,
	}, nil
}

func (s *AdminService) getPaymentMethodStats(ctx context.Context, startDate, endDate time.Time) (map[string]int, error) {
	// Placeholder implementation
	return map[string]int{
		"stripe":  80,
		"paypal":  15,
		"other":   5,
	}, nil
}

func (s *AdminService) getUserRegistrations(ctx context.Context, days int) ([]*domain.DailyRegistration, error) {
	// Placeholder implementation
	var registrations []*domain.DailyRegistration

	for i := 0; i < days; i++ {
		date := time.Now().AddDate(0, 0, -i)
		reg := &domain.DailyRegistration{
			Date:  date,
			Count: 5, // Placeholder value
		}
		registrations = append(registrations, reg)
	}

	return registrations, nil
}

func (s *AdminService) getActiveUsers(ctx context.Context, days int) (int, error) {
	// Placeholder implementation
	// In a real implementation, count unique users who placed orders in the last N days
	return 150, nil
}

func (s *AdminService) getLowStockProducts(ctx context.Context, threshold int) ([]*domain.Product, error) {
	// Placeholder implementation
	// In a real implementation, this would query products with low variant stock
	filters := repo.ProductFilters{Limit: 10}
	return s.ProductRepo.List(ctx, filters)
}

func (s *AdminService) getOutOfStockProducts(ctx context.Context) ([]*domain.Product, error) {
	// Placeholder implementation
	// In a real implementation, this would query products with zero stock
	filters := repo.ProductFilters{Limit: 10}
	return s.ProductRepo.List(ctx, filters)
}