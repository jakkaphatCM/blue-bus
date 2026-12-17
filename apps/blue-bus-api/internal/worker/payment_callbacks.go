package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"

	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/paysig"
)

// RunPaymentCallbacks delivers due simulated-payment callbacks every
// PaymentCallbackPollInterval: claim (a short statement), POST the signed
// body to the API's callback URL with no transaction open, and mark the row
// delivered on a 2xx. Undelivered rows are re-claimed after their lease.
// Stop cancels the cycle in flight and waits for the loop to exit. It runs
// only when the simulator is the configured gateway and claims only
// simulator rows (Omise attempts are settled by RunPaymentGatewayPoll).
func RunPaymentCallbacks(lc fx.Lifecycle, payments usecase.PaymentUsecase, cfg *config.Config, log *zap.Logger) {
	if cfg.PaymentGateway != config.PaymentGatewaySimulator {
		return
	}
	log = log.Named("payment-callbacks")
	sender := NewCallbackSender(cfg.PaymentCallbackURL, []byte(cfg.PaymentCallbackSecret), time.Now)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				defer close(done)
				t := time.NewTicker(cfg.PaymentCallbackPollInterval)
				defer t.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case <-t.C:
					}
					DeliverDueCallbacks(ctx, payments, sender, log)
				}
			}()
			return nil
		},
		OnStop: func(stopCtx context.Context) error {
			cancel()
			select {
			case <-done:
				return nil
			case <-stopCtx.Done():
				return stopCtx.Err()
			}
		},
	})
}

// DeliverDueCallbacks runs one claim-and-deliver cycle and returns how many
// jobs were delivered. Jobs are delivered sequentially and ctx cuts the cycle
// short. Failures are logged and left for the lease to retry.
func DeliverDueCallbacks(ctx context.Context, payments usecase.PaymentUsecase, sender *CallbackSender, log *zap.Logger) int {
	jobs, err := payments.ClaimDueCallbacks(ctx)
	if err != nil {
		if ctx.Err() == nil {
			log.Error("claim payment callbacks", zap.Error(err))
		}
		return 0
	}
	delivered := 0
	for _, job := range jobs {
		if ctx.Err() != nil {
			return delivered
		}
		if err := sender.deliver(ctx, job); err != nil {
			if ctx.Err() != nil {
				return delivered
			}
			fields := []zap.Field{zap.String("paymentId", job.Body.PaymentID), zap.Int("attempt", job.Attempt), zap.Error(err)}
			if job.Attempt >= usecase.CallbackMaxAttempts {
				log.Error("payment callback given up", fields...)
			} else {
				log.Warn("payment callback failed", fields...)
			}
			continue
		}
		if err := payments.MarkCallbackDelivered(ctx, job.PaymentID); err != nil {
			if ctx.Err() == nil {
				log.Error("mark payment callback delivered", zap.String("paymentId", job.Body.PaymentID), zap.Error(err))
			}
			continue
		}
		delivered++
	}
	return delivered
}

// CallbackSender signs and POSTs callbacks to the API's own callback route.
type CallbackSender struct {
	client *http.Client
	url    string
	secret []byte
	now    func() time.Time
}

// NewCallbackSender builds a sender with the 5s HTTP timeout. now stamps the
// signature.
func NewCallbackSender(url string, secret []byte, now func() time.Time) *CallbackSender {
	return &CallbackSender{client: &http.Client{Timeout: usecase.CallbackSendTimeout}, url: url, secret: secret, now: now}
}

// deliver sends the job's callback and succeeds when a request got a 2xx. A
// Duplicate job sends the identical signed request twice in parallel.
func (s *CallbackSender) deliver(ctx context.Context, job usecase.CallbackJob) error {
	body, err := json.Marshal(job.Body)
	if err != nil {
		return err
	}
	ts := s.now().Unix()
	sig := paysig.Sign(s.secret, ts, body)

	n := 1
	if job.Duplicate {
		n = 2
	}
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = s.post(ctx, body, ts, sig)
		}()
	}
	wg.Wait()
	var last error
	for _, e := range errs {
		if e == nil {
			return nil
		}
		last = e
	}
	return last
}

func (s *CallbackSender) post(ctx context.Context, body []byte, ts int64, sig string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(paysig.HeaderTimestamp, strconv.FormatInt(ts, 10))
	req.Header.Set(paysig.HeaderSignature, sig)
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("callback status %d", resp.StatusCode)
	}
	return nil
}
