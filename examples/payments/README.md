# Offline Stars checkout

From the SDK root run either command without a token.

```sh
go run ./examples/payments
go test -v ./examples/payments
```

The [simulation](main.go) creates a mock invoice for ten Stars, rejects a
nine-Star checkout, accepts the correct amount and delivers the same charge
twice with different update IDs. The entitlement is granted once.

```text
Checkout approved: false
Checkout approved: true
New entitlement: true
New entitlement: false
```

The store lasts only for this process. In a real application load orders
from trusted storage and commit the grant and deduplication records in
one transaction. Review any second charge for a completed order.
See the [tests](main_test.go) and [subscription and refund examples](../patterns/commerce_test.go).
