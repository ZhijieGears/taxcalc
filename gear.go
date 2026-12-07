package taxcalc

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ogen-go/ogen/ogenerrors"

	"github.com/ZhijieGears/taxcalc/gen"
	"github.com/ZhijieGears/taxcalc/ops"
)

//go:embed gear.yaml
var Manifest []byte

type Gear struct {
	rules map[string]func() (countryRules, error)
	now   func() time.Time
}

// countryRules carries datapack.ErrMissing when the country's package is not installed: its requests answer
// gear.data_missing, those of the other countries work (launchpad docs/platform/gears.md section 3.3).
type countryRules struct {
	r       *ops.Rules
	pack    *datapack.Pack
	missing error
}

var _ gen.Handler = (*Gear)(nil)

// New opens the Gear on a data directory; its load units (launchpad docs/platform/performance.md section 2) are the
// taxrules-country-<CC> packages and the rules read from each.
func New(dataDir string, c gearkit.Config) (*Gear, *gearkit.Units, error) {
	units := gearkit.NewUnits(c)
	data, err := units.Data(dataDir, Manifest)
	if err != nil {
		return nil, nil, err
	}
	m, err := datapack.ParseManifest(Manifest)
	if err != nil {
		return nil, nil, err
	}
	g := &Gear{rules: map[string]func() (countryRules, error){}, now: time.Now}
	for _, d := range m.Data {
		cc, ok := strings.CutPrefix(d.Name, datapack.CountryPackage("taxrules", ""))
		if !ok {
			continue
		}
		g.rules[cc] = gearkit.Unit(units, d.Name, func() (countryRules, error) {
			p, err := data.Get(d.Name)
			if errors.Is(err, datapack.ErrMissing) {
				return countryRules{missing: err}, nil
			}
			if err != nil {
				return countryRules{}, err
			}
			r, err := ops.NewRules(p)
			return countryRules{r: r, pack: p}, err
		})
	}
	if err := units.Start(); err != nil {
		return nil, nil, err
	}
	return g, units, nil
}

func Open(dataDir string, c gearkit.Config) (http.Handler, error) {
	g, _, err := New(dataDir, c)
	if err != nil {
		return nil, err
	}
	return Handler(g)
}

func (g *Gear) NewError(ctx context.Context, err error) *gen.ProblemStatusCode {
	p := gearkit.ProblemFor(ctx, err)
	return &gen.ProblemStatusCode{StatusCode: p.Status, Response: gen.Problem{
		Type: "about:blank", Status: p.Status, Code: p.Code, Retryable: p.Retryable,
		Detail: gen.NewOptString(p.Detail),
	}}
}

func Handler(g *Gear) (http.Handler, error) {
	return gen.NewServer(g,
		gen.WithErrorHandler(gearkit.ErrorHandler),
		gen.WithNotFound(gearkit.NotFound),
		gen.WithMethodNotAllowed(gearkit.MethodNotAllowed),
	)
}

// invalid makes err an invalid request (gear.invalid_request, 400): ogen v1.27.0 reports the errors of an
// ogenerrors.Error with its code.
func invalid(err error) error { return &ogenerrors.DecodeRequestError{Err: err} }

func country[F any](g *Gear, cc string, calc func(string) (F, bool)) (*ops.Rules, F, error) {
	var none F
	f, ok := calc(cc)
	load, has := g.rules[cc]
	if !ok || !has {
		return nil, none, invalid(fmt.Errorf("no rules of country %q for this operation", cc))
	}
	r, err := load()
	if err != nil {
		return nil, none, err
	}
	if r.missing != nil {
		return nil, none, r.missing
	}
	rules := *r.r
	rules.Stale = r.pack.Stale(g.now())
	return &rules, f, nil
}

func each[V, R any](values []V, f func(V) R) []R {
	out := make([]R, len(values))
	for i, v := range values {
		out[i] = f(v)
	}
	return out
}

func (g *Gear) WithholdIncomeTax(_ context.Context, req *gen.WithholdingRequest) (*gen.WithholdIncomeTaxOK, error) {
	r, calc, err := country(g, req.Country, ops.Withholder)
	if err != nil {
		return nil, err
	}
	return &gen.WithholdIncomeTaxOK{Results: each(req.Items, func(it gen.WithholdingItem) gen.WithholdingResult {
		return calc(r, it)
	})}, nil
}

func (g *Gear) AssessIncomeTax(_ context.Context, req *gen.AnnualRequest) (*gen.AssessIncomeTaxOK, error) {
	r, calc, err := country(g, req.Country, ops.Assessor)
	if err != nil {
		return nil, err
	}
	return &gen.AssessIncomeTaxOK{Results: each(req.Items, func(it gen.AnnualItem) gen.AnnualResult { return calc(r, it) })}, nil
}

func (g *Gear) GrossFromNet(_ context.Context, req *gen.GrossFromNetRequest) (*gen.GrossFromNetOK, error) {
	r, calc, err := country(g, req.Country, ops.Grosser)
	if err != nil {
		return nil, err
	}
	return &gen.GrossFromNetOK{Results: each(req.Items, func(it gen.GrossFromNetItem) gen.GrossFromNetResult {
		return calc(r, it)
	})}, nil
}

func (g *Gear) CalculateVat(_ context.Context, req *gen.VatRequest) (*gen.CalculateVatOK, error) {
	r, calc, err := country(g, req.Country, ops.VAT)
	if err != nil {
		return nil, err
	}
	mode := req.Rounding.Or(gen.VatRoundingDocument)
	return &gen.CalculateVatOK{Results: each(req.Items, func(it gen.VatItem) gen.VatResult { return calc(r, mode, it) })}, nil
}

func (g *Gear) CalculateLevies(_ context.Context, req *gen.LevyRequest) (*gen.CalculateLeviesOK, error) {
	r, calc, err := country(g, req.Country, ops.Levy)
	if err != nil {
		return nil, err
	}
	return &gen.CalculateLeviesOK{Results: each(req.Items, func(it gen.LevyItem) gen.LevyResult { return calc(r, it) })}, nil
}

func (g *Gear) PrepayCorporateTax(_ context.Context, req *gen.CorporatePrepaymentRequest) (*gen.PrepayCorporateTaxOK, error) {
	r, calc, err := country(g, req.Country, ops.CorporatePrepayment)
	if err != nil {
		return nil, err
	}
	return &gen.PrepayCorporateTaxOK{Results: each(req.Items, func(it gen.CorporatePrepaymentItem) gen.CorporatePrepaymentResult {
		return calc(r, it)
	})}, nil
}

func (g *Gear) CalculateContributions(_ context.Context, req *gen.ContributionRequest) (*gen.CalculateContributionsOK, error) {
	r, calc, err := country(g, req.Country, ops.Contributions)
	if err != nil {
		return nil, err
	}
	return &gen.CalculateContributionsOK{Results: each(req.Items, func(it gen.ContributionItem) gen.ContributionResult {
		return calc(r, it)
	})}, nil
}
