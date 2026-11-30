package mocking

type PaymentGateway interface {
	Charge(amount int) error
}

type CheckoutService struct {
	gw PaymentGateway
}

func (c *CheckoutService) Checkout(amount int) (string, error) {
	if err := c.gw.Charge(amount); err != nil {
		return "", err
	}
	return "paid", nil
}
