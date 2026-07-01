# Stripe Webhooks

Configure the backend endpoint:

```text
POST /v1/payments/stripe/webhook
```

Recommended events:

- `checkout.session.completed`
- `customer.subscription.created`
- `customer.subscription.updated`
- `customer.subscription.deleted`
- `invoice.payment_succeeded`
- `invoice.payment_failed`

The Go handler verifies the `Stripe-Signature` header with `STRIPE_WEBHOOK_SECRET`.

Apple and Google in-app purchase validation should be completed behind the `ReceiptValidator` interfaces in `backend/internal/payments/iap.go`.
