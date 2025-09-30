package repo

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"ecom-api/domain"
)

type OrderRepo interface {
	Create(ctx context.Context, o *domain.Order) error
	FindByID(ctx context.Context, id string) (*domain.Order, error)
	FindByOrderNumber(ctx context.Context, orderNumber string) (*domain.Order, error)
	FindByUserID(ctx context.Context, userID string, limit, offset int) ([]*domain.Order, error)
	List(ctx context.Context, filters OrderFilters) ([]*domain.Order, error)
	Update(ctx context.Context, o *domain.Order) error
	UpdateStatus(ctx context.Context, id, status string) error
	UpdatePaymentStatus(ctx context.Context, id, paymentStatus, paymentIntentID string) error
	Delete(ctx context.Context, id string) error
	Count(ctx context.Context, filters OrderFilters) (int, error)
	GetOrderStats(ctx context.Context) (map[string]int, error)
}

type AddressRepo interface {
	Create(ctx context.Context, addr *domain.Address) error
	FindByID(ctx context.Context, id string) (*domain.Address, error)
	FindByUserID(ctx context.Context, userID string) ([]*domain.Address, error)
	Update(ctx context.Context, addr *domain.Address) error
	SetDefault(ctx context.Context, userID, addressID string) error
	Delete(ctx context.Context, id string) error
}

type PaymentRepo interface {
	Create(ctx context.Context, p *domain.Payment) error
	FindByOrderID(ctx context.Context, orderID string) ([]*domain.Payment, error)
	FindByPaymentIntentID(ctx context.Context, paymentIntentID string) (*domain.Payment, error)
	Update(ctx context.Context, p *domain.Payment) error
}

type ShipmentRepo interface {
	Create(ctx context.Context, s *domain.Shipment) error
	FindByOrderID(ctx context.Context, orderID string) ([]*domain.Shipment, error)
	FindByID(ctx context.Context, id string) (*domain.Shipment, error)
	Update(ctx context.Context, s *domain.Shipment) error
	UpdateStatus(ctx context.Context, id, status string) error
}

type OrderFilters struct {
	Status        *string
	PaymentStatus *string
	UserID        *string
	DateFrom      *string
	DateTo        *string
	MinAmount     *int
	MaxAmount     *int
	Limit         int
	Offset        int
	SortBy        string // "created_at", "total_cents", "order_number"
	SortDirection string // "asc", "desc"
}

type OrderRepoPG struct {
	DB *sql.DB
}

func (r *OrderRepoPG) Create(ctx context.Context, o *domain.Order) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	q := `INSERT INTO orders (order_number, user_id, status, subtotal_cents, tax_cents, shipping_cents, total_cents, currency, payment_status, payment_intent_id, shipping_address_id, billing_address_id, notes)
		  VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		  RETURNING id, created_at, updated_at`
	err = tx.QueryRowContext(ctx, q, o.OrderNumber, o.UserID, o.Status, o.SubtotalCents, o.TaxCents, o.ShippingCents, o.TotalCents, o.Currency, o.PaymentStatus, o.PaymentIntentID, o.ShippingAddressID, o.BillingAddressID, o.Notes).
		Scan(&o.ID, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return err
	}

	for _, item := range o.Items {
		itemQ := `INSERT INTO order_items (order_id, product_id, variant_id, title, size, color, price_cents, qty)
				  VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`
		err = tx.QueryRowContext(ctx, itemQ, o.ID, item.ProductID, item.VariantID, item.Title, item.Size, item.Color, item.PriceCents, item.Qty).
			Scan(&item.ID)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *OrderRepoPG) FindByID(ctx context.Context, id string) (*domain.Order, error) {
	q := `SELECT o.id, o.order_number, o.user_id, o.status, o.subtotal_cents, o.tax_cents, o.shipping_cents, o.total_cents, o.currency, o.payment_status, o.payment_intent_id, o.shipping_address_id, o.billing_address_id, o.notes, o.created_at, o.updated_at,
		         u.id, u.name, u.email
		  FROM orders o
		  JOIN users u ON o.user_id = u.id
		  WHERE o.id = $1`

	var order domain.Order
	var user domain.User
	err := r.DB.QueryRowContext(ctx, q, id).Scan(
		&order.ID, &order.OrderNumber, &order.UserID, &order.Status, &order.SubtotalCents, &order.TaxCents, &order.ShippingCents, &order.TotalCents, &order.Currency, &order.PaymentStatus, &order.PaymentIntentID, &order.ShippingAddressID, &order.BillingAddressID, &order.Notes, &order.CreatedAt, &order.UpdatedAt,
		&user.ID, &user.Name, &user.Email,
	)
	if err != nil {
		return nil, err
	}
	order.User = &user

	// Load order items
	items, err := r.getOrderItems(ctx, id)
	if err != nil {
		return nil, err
	}
	order.Items = items

	// Load addresses
	if order.ShippingAddressID != nil {
		shippingAddr, err := r.getAddress(ctx, *order.ShippingAddressID)
		if err == nil {
			order.ShippingAddress = shippingAddr
		}
	}

	if order.BillingAddressID != nil {
		billingAddr, err := r.getAddress(ctx, *order.BillingAddressID)
		if err == nil {
			order.BillingAddress = billingAddr
		}
	}

	return &order, nil
}

func (r *OrderRepoPG) FindByOrderNumber(ctx context.Context, orderNumber string) (*domain.Order, error) {
	q := `SELECT id FROM orders WHERE order_number = $1`
	var id string
	err := r.DB.QueryRowContext(ctx, q, orderNumber).Scan(&id)
	if err != nil {
		return nil, err
	}
	return r.FindByID(ctx, id)
}

func (r *OrderRepoPG) FindByUserID(ctx context.Context, userID string, limit, offset int) ([]*domain.Order, error) {
	filters := OrderFilters{
		UserID: &userID,
		Limit:  limit,
		Offset: offset,
	}
	return r.List(ctx, filters)
}

func (r *OrderRepoPG) List(ctx context.Context, filters OrderFilters) ([]*domain.Order, error) {
	query := `SELECT o.id, o.order_number, o.user_id, o.status, o.subtotal_cents, o.tax_cents, o.shipping_cents, o.total_cents, o.currency, o.payment_status, o.payment_intent_id, o.shipping_address_id, o.billing_address_id, o.notes, o.created_at, o.updated_at,
		             u.id, u.name, u.email
		      FROM orders o
		      JOIN users u ON o.user_id = u.id`

	var conditions []string
	var args []interface{}
	argIndex := 1

	if filters.Status != nil {
		conditions = append(conditions, fmt.Sprintf("o.status = $%d", argIndex))
		args = append(args, *filters.Status)
		argIndex++
	}

	if filters.PaymentStatus != nil {
		conditions = append(conditions, fmt.Sprintf("o.payment_status = $%d", argIndex))
		args = append(args, *filters.PaymentStatus)
		argIndex++
	}

	if filters.UserID != nil {
		conditions = append(conditions, fmt.Sprintf("o.user_id = $%d", argIndex))
		args = append(args, *filters.UserID)
		argIndex++
	}

	if filters.DateFrom != nil {
		conditions = append(conditions, fmt.Sprintf("o.created_at >= $%d", argIndex))
		args = append(args, *filters.DateFrom)
		argIndex++
	}

	if filters.DateTo != nil {
		conditions = append(conditions, fmt.Sprintf("o.created_at <= $%d", argIndex))
		args = append(args, *filters.DateTo)
		argIndex++
	}

	if filters.MinAmount != nil {
		conditions = append(conditions, fmt.Sprintf("o.total_cents >= $%d", argIndex))
		args = append(args, *filters.MinAmount)
		argIndex++
	}

	if filters.MaxAmount != nil {
		conditions = append(conditions, fmt.Sprintf("o.total_cents <= $%d", argIndex))
		args = append(args, *filters.MaxAmount)
		argIndex++
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	// Add sorting
	sortBy := "created_at"
	sortDirection := "DESC"
	if filters.SortBy != "" {
		sortBy = filters.SortBy
	}
	if filters.SortDirection != "" {
		sortDirection = strings.ToUpper(filters.SortDirection)
	}
	query += fmt.Sprintf(" ORDER BY o.%s %s", sortBy, sortDirection)

	// Add pagination
	if filters.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filters.Limit)
		argIndex++
	}
	if filters.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, filters.Offset)
	}

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*domain.Order
	for rows.Next() {
		var order domain.Order
		var user domain.User
		err := rows.Scan(
			&order.ID, &order.OrderNumber, &order.UserID, &order.Status, &order.SubtotalCents, &order.TaxCents, &order.ShippingCents, &order.TotalCents, &order.Currency, &order.PaymentStatus, &order.PaymentIntentID, &order.ShippingAddressID, &order.BillingAddressID, &order.Notes, &order.CreatedAt, &order.UpdatedAt,
			&user.ID, &user.Name, &user.Email,
		)
		if err != nil {
			return nil, err
		}
		order.User = &user
		orders = append(orders, &order)
	}

	return orders, rows.Err()
}

func (r *OrderRepoPG) Update(ctx context.Context, o *domain.Order) error {
	q := `UPDATE orders SET status=$2, subtotal_cents=$3, tax_cents=$4, shipping_cents=$5, total_cents=$6, payment_status=$7, payment_intent_id=$8, shipping_address_id=$9, billing_address_id=$10, notes=$11, updated_at=NOW()
		  WHERE id=$1 RETURNING updated_at`
	return r.DB.QueryRowContext(ctx, q, o.ID, o.Status, o.SubtotalCents, o.TaxCents, o.ShippingCents, o.TotalCents, o.PaymentStatus, o.PaymentIntentID, o.ShippingAddressID, o.BillingAddressID, o.Notes).
		Scan(&o.UpdatedAt)
}

func (r *OrderRepoPG) UpdateStatus(ctx context.Context, id, status string) error {
	q := `UPDATE orders SET status = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id, status)
	return err
}

func (r *OrderRepoPG) UpdatePaymentStatus(ctx context.Context, id, paymentStatus, paymentIntentID string) error {
	q := `UPDATE orders SET payment_status = $2, payment_intent_id = $3, updated_at = NOW() WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id, paymentStatus, paymentIntentID)
	return err
}

func (r *OrderRepoPG) Delete(ctx context.Context, id string) error {
	q := `DELETE FROM orders WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id)
	return err
}

func (r *OrderRepoPG) Count(ctx context.Context, filters OrderFilters) (int, error) {
	query := `SELECT COUNT(*) FROM orders o`

	var conditions []string
	var args []interface{}
	argIndex := 1

	if filters.Status != nil {
		conditions = append(conditions, fmt.Sprintf("o.status = $%d", argIndex))
		args = append(args, *filters.Status)
		argIndex++
	}

	if filters.PaymentStatus != nil {
		conditions = append(conditions, fmt.Sprintf("o.payment_status = $%d", argIndex))
		args = append(args, *filters.PaymentStatus)
		argIndex++
	}

	if filters.UserID != nil {
		conditions = append(conditions, fmt.Sprintf("o.user_id = $%d", argIndex))
		args = append(args, *filters.UserID)
		argIndex++
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	var count int
	err := r.DB.QueryRowContext(ctx, query, args...).Scan(&count)
	return count, err
}

func (r *OrderRepoPG) GetOrderStats(ctx context.Context) (map[string]int, error) {
	q := `SELECT status, COUNT(*) FROM orders GROUP BY status`
	rows, err := r.DB.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := make(map[string]int)
	for rows.Next() {
		var status string
		var count int
		err := rows.Scan(&status, &count)
		if err != nil {
			return nil, err
		}
		stats[status] = count
	}

	return stats, rows.Err()
}

func (r *OrderRepoPG) getOrderItems(ctx context.Context, orderID string) ([]domain.OrderItem, error) {
	q := `SELECT id, order_id, product_id, variant_id, title, size, color, price_cents, qty
		  FROM order_items WHERE order_id = $1 ORDER BY id`
	rows, err := r.DB.QueryContext(ctx, q, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.OrderItem
	for rows.Next() {
		var item domain.OrderItem
		err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.VariantID, &item.Title, &item.Size, &item.Color, &item.PriceCents, &item.Qty)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (r *OrderRepoPG) getAddress(ctx context.Context, id string) (*domain.Address, error) {
	q := `SELECT id, user_id, type, first_name, last_name, company, address1, address2, city, state, postal_code, country, phone, is_default, created_at, updated_at
		  FROM addresses WHERE id = $1`
	var addr domain.Address
	err := r.DB.QueryRowContext(ctx, q, id).Scan(&addr.ID, &addr.UserID, &addr.Type, &addr.FirstName, &addr.LastName, &addr.Company, &addr.Address1, &addr.Address2, &addr.City, &addr.State, &addr.PostalCode, &addr.Country, &addr.Phone, &addr.IsDefault, &addr.CreatedAt, &addr.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &addr, nil
}

// Address Repository Implementation
type AddressRepoPG struct {
	DB *sql.DB
}

func (r *AddressRepoPG) Create(ctx context.Context, addr *domain.Address) error {
	q := `INSERT INTO addresses (user_id, type, first_name, last_name, company, address1, address2, city, state, postal_code, country, phone, is_default)
		  VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		  RETURNING id, created_at, updated_at`
	return r.DB.QueryRowContext(ctx, q, addr.UserID, addr.Type, addr.FirstName, addr.LastName, addr.Company, addr.Address1, addr.Address2, addr.City, addr.State, addr.PostalCode, addr.Country, addr.Phone, addr.IsDefault).
		Scan(&addr.ID, &addr.CreatedAt, &addr.UpdatedAt)
}

func (r *AddressRepoPG) FindByID(ctx context.Context, id string) (*domain.Address, error) {
	q := `SELECT id, user_id, type, first_name, last_name, company, address1, address2, city, state, postal_code, country, phone, is_default, created_at, updated_at
		  FROM addresses WHERE id = $1`
	var addr domain.Address
	err := r.DB.QueryRowContext(ctx, q, id).Scan(&addr.ID, &addr.UserID, &addr.Type, &addr.FirstName, &addr.LastName, &addr.Company, &addr.Address1, &addr.Address2, &addr.City, &addr.State, &addr.PostalCode, &addr.Country, &addr.Phone, &addr.IsDefault, &addr.CreatedAt, &addr.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &addr, nil
}

func (r *AddressRepoPG) FindByUserID(ctx context.Context, userID string) ([]*domain.Address, error) {
	q := `SELECT id, user_id, type, first_name, last_name, company, address1, address2, city, state, postal_code, country, phone, is_default, created_at, updated_at
		  FROM addresses WHERE user_id = $1 ORDER BY is_default DESC, created_at DESC`
	rows, err := r.DB.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var addresses []*domain.Address
	for rows.Next() {
		var addr domain.Address
		err := rows.Scan(&addr.ID, &addr.UserID, &addr.Type, &addr.FirstName, &addr.LastName, &addr.Company, &addr.Address1, &addr.Address2, &addr.City, &addr.State, &addr.PostalCode, &addr.Country, &addr.Phone, &addr.IsDefault, &addr.CreatedAt, &addr.UpdatedAt)
		if err != nil {
			return nil, err
		}
		addresses = append(addresses, &addr)
	}

	return addresses, rows.Err()
}

func (r *AddressRepoPG) Update(ctx context.Context, addr *domain.Address) error {
	q := `UPDATE addresses SET type=$2, first_name=$3, last_name=$4, company=$5, address1=$6, address2=$7, city=$8, state=$9, postal_code=$10, country=$11, phone=$12, is_default=$13, updated_at=NOW()
		  WHERE id=$1 RETURNING updated_at`
	return r.DB.QueryRowContext(ctx, q, addr.ID, addr.Type, addr.FirstName, addr.LastName, addr.Company, addr.Address1, addr.Address2, addr.City, addr.State, addr.PostalCode, addr.Country, addr.Phone, addr.IsDefault).
		Scan(&addr.UpdatedAt)
}

func (r *AddressRepoPG) SetDefault(ctx context.Context, userID, addressID string) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Clear existing default
	_, err = tx.ExecContext(ctx, `UPDATE addresses SET is_default = false WHERE user_id = $1`, userID)
	if err != nil {
		return err
	}

	// Set new default
	_, err = tx.ExecContext(ctx, `UPDATE addresses SET is_default = true WHERE id = $1`, addressID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *AddressRepoPG) Delete(ctx context.Context, id string) error {
	q := `DELETE FROM addresses WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id)
	return err
}

// Payment Repository Implementation
type PaymentRepoPG struct {
	DB *sql.DB
}

func (r *PaymentRepoPG) Create(ctx context.Context, p *domain.Payment) error {
	q := `INSERT INTO payments (order_id, payment_intent_id, method, status, amount_cents, currency, gateway_response, processed_at)
		  VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		  RETURNING id, created_at`
	return r.DB.QueryRowContext(ctx, q, p.OrderID, p.PaymentIntentID, p.Method, p.Status, p.AmountCents, p.Currency, p.GatewayResponse, p.ProcessedAt).
		Scan(&p.ID, &p.CreatedAt)
}

func (r *PaymentRepoPG) FindByOrderID(ctx context.Context, orderID string) ([]*domain.Payment, error) {
	q := `SELECT id, order_id, payment_intent_id, method, status, amount_cents, currency, gateway_response, created_at, processed_at
		  FROM payments WHERE order_id = $1 ORDER BY created_at DESC`
	rows, err := r.DB.QueryContext(ctx, q, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []*domain.Payment
	for rows.Next() {
		var p domain.Payment
		err := rows.Scan(&p.ID, &p.OrderID, &p.PaymentIntentID, &p.Method, &p.Status, &p.AmountCents, &p.Currency, &p.GatewayResponse, &p.CreatedAt, &p.ProcessedAt)
		if err != nil {
			return nil, err
		}
		payments = append(payments, &p)
	}

	return payments, rows.Err()
}

func (r *PaymentRepoPG) FindByPaymentIntentID(ctx context.Context, paymentIntentID string) (*domain.Payment, error) {
	q := `SELECT id, order_id, payment_intent_id, method, status, amount_cents, currency, gateway_response, created_at, processed_at
		  FROM payments WHERE payment_intent_id = $1`
	var p domain.Payment
	err := r.DB.QueryRowContext(ctx, q, paymentIntentID).Scan(&p.ID, &p.OrderID, &p.PaymentIntentID, &p.Method, &p.Status, &p.AmountCents, &p.Currency, &p.GatewayResponse, &p.CreatedAt, &p.ProcessedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PaymentRepoPG) Update(ctx context.Context, p *domain.Payment) error {
	q := `UPDATE payments SET method=$2, status=$3, amount_cents=$4, currency=$5, gateway_response=$6, processed_at=$7
		  WHERE id=$1`
	_, err := r.DB.ExecContext(ctx, q, p.ID, p.Method, p.Status, p.AmountCents, p.Currency, p.GatewayResponse, p.ProcessedAt)
	return err
}

// Shipment Repository Implementation
type ShipmentRepoPG struct {
	DB *sql.DB
}

func (r *ShipmentRepoPG) Create(ctx context.Context, s *domain.Shipment) error {
	q := `INSERT INTO shipments (order_id, tracking_number, carrier, method, status, shipped_at, delivered_at)
		  VALUES ($1, $2, $3, $4, $5, $6, $7)
		  RETURNING id, created_at, updated_at`
	return r.DB.QueryRowContext(ctx, q, s.OrderID, s.TrackingNumber, s.Carrier, s.Method, s.Status, s.ShippedAt, s.DeliveredAt).
		Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
}

func (r *ShipmentRepoPG) FindByOrderID(ctx context.Context, orderID string) ([]*domain.Shipment, error) {
	q := `SELECT id, order_id, tracking_number, carrier, method, status, shipped_at, delivered_at, created_at, updated_at
		  FROM shipments WHERE order_id = $1 ORDER BY created_at DESC`
	rows, err := r.DB.QueryContext(ctx, q, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shipments []*domain.Shipment
	for rows.Next() {
		var s domain.Shipment
		err := rows.Scan(&s.ID, &s.OrderID, &s.TrackingNumber, &s.Carrier, &s.Method, &s.Status, &s.ShippedAt, &s.DeliveredAt, &s.CreatedAt, &s.UpdatedAt)
		if err != nil {
			return nil, err
		}
		shipments = append(shipments, &s)
	}

	return shipments, rows.Err()
}

func (r *ShipmentRepoPG) FindByID(ctx context.Context, id string) (*domain.Shipment, error) {
	q := `SELECT id, order_id, tracking_number, carrier, method, status, shipped_at, delivered_at, created_at, updated_at
		  FROM shipments WHERE id = $1`
	var s domain.Shipment
	err := r.DB.QueryRowContext(ctx, q, id).Scan(&s.ID, &s.OrderID, &s.TrackingNumber, &s.Carrier, &s.Method, &s.Status, &s.ShippedAt, &s.DeliveredAt, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *ShipmentRepoPG) Update(ctx context.Context, s *domain.Shipment) error {
	q := `UPDATE shipments SET tracking_number=$2, carrier=$3, method=$4, status=$5, shipped_at=$6, delivered_at=$7, updated_at=NOW()
		  WHERE id=$1 RETURNING updated_at`
	return r.DB.QueryRowContext(ctx, q, s.ID, s.TrackingNumber, s.Carrier, s.Method, s.Status, s.ShippedAt, s.DeliveredAt).
		Scan(&s.UpdatedAt)
}

func (r *ShipmentRepoPG) UpdateStatus(ctx context.Context, id, status string) error {
	q := `UPDATE shipments SET status = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id, status)
	return err
}
