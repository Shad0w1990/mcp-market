package formulalab

import (
	"errors"
	"math"
	"math/rand"
	"sort"
)

// CalculateSpearmanIC computes the Spearman rank correlation between scores and forward returns.
// Ties are resolved using standard fractional average ranking.
func CalculateSpearmanIC(scores, returns []float64) (float64, error) {
	n := len(scores)
	if n != len(returns) {
		return 0, errors.New("scores and returns slice lengths do not match")
	}
	if n < 2 {
		return 0, nil
	}

	rankScores := computeFractionalRanks(scores)
	rankReturns := computeFractionalRanks(returns)

	return computePearsonCorrelation(rankScores, rankReturns), nil
}

func computeFractionalRanks(values []float64) []float64 {
	n := len(values)
	type pair struct {
		val float64
		idx int
	}
	pairs := make([]pair, n)
	for i, v := range values {
		pairs[i] = pair{val: v, idx: i}
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].val < pairs[j].val
	})

	ranks := make([]float64, n)
	i := 0
	for i < n {
		j := i
		for j+1 < n && math.Abs(pairs[j+1].val-pairs[i].val) < 1e-12 {
			j++
		}
		var sumRank float64
		for k := i; k <= j; k++ {
			sumRank += float64(k + 1)
		}
		avgRank := sumRank / float64(j-i+1)
		for k := i; k <= j; k++ {
			ranks[pairs[k].idx] = avgRank
		}
		i = j + 1
	}
	return ranks
}

func computePearsonCorrelation(x, y []float64) float64 {
	n := float64(len(x))
	if n < 2 {
		return 0
	}

	var sumX, sumY float64
	for i := 0; i < len(x); i++ {
		sumX += x[i]
		sumY += y[i]
	}
	meanX := sumX / n
	meanY := sumY / n

	var num, denX, denY float64
	for i := 0; i < len(x); i++ {
		dx := x[i] - meanX
		dy := y[i] - meanY
		num += dx * dy
		denX += dx * dx
		denY += dy * dy
	}

	denom := math.Sqrt(denX * denY)
	if denom < 1e-12 {
		return 0
	}
	corr := num / denom
	if corr > 1.0 {
		return 1.0
	}
	if corr < -1.0 {
		return -1.0
	}
	return corr
}

// CalculateDeflatedSharpe computes the Deflated Sharpe Ratio (DSR) by Bailey & López de Prado.
// It penalizes the estimated Sharpe/ICIR based on the number of trials tested, variance of trials,
// skewness, and kurtosis. Returns a probability value in [0, 1].
func CalculateDeflatedSharpe(estimatedSharpe float64, numTrials int, varSharpe float64, skewness float64, kurtosis float64, sampleLength int) float64 {
	if numTrials <= 1 {
		numTrials = 1
	}
	if sampleLength <= 2 {
		return 0.5
	}
	if varSharpe <= 0 {
		varSharpe = 1.0
	}
	if kurtosis < 1.0 {
		kurtosis = 3.0 // Default normal kurtosis
	}

	// Expected maximum Sharpe under null hypothesis of independent trials:
	// E[max] ≈ sqrt(varSharpe) * ((1 - gamma) * Z^{-1}(1 - 1/N) + gamma * Z^{-1}(1 - 1/(N * e)))
	// Approximated by standard extreme value theory:
	eulerGamma := 0.57721566490153286
	logN := math.Log(float64(numTrials))
	var expectedMaxSR float64
	if numTrials > 1 {
		sqrt2LogN := math.Sqrt(2.0 * logN)
		expectedMaxSR = math.Sqrt(varSharpe) * (sqrt2LogN + (eulerGamma / sqrt2LogN))
	} else {
		expectedMaxSR = 0.0
	}

	// Asymptotic standard deviation of Sharpe ratio
	// var(SR) = (1 - skew * SR + ((kurt - 1) / 4) * SR^2) / (T - 1)
	srVarianceNumerator := 1.0 - (skewness * estimatedSharpe) + (((kurtosis - 1.0) / 4.0) * estimatedSharpe * estimatedSharpe)
	if srVarianceNumerator <= 0 {
		srVarianceNumerator = 1.0
	}
	srStd := math.Sqrt(srVarianceNumerator / float64(sampleLength-1))

	if srStd < 1e-12 {
		return 0.5
	}

	z := (estimatedSharpe - expectedMaxSR) / srStd
	return normalCDF(z)
}

// BlockBootstrapIC resamples contiguous blocks of daily ICs to compute empirical p-value and confidence interval.
func BlockBootstrapIC(dailyICs []float64, blockSize int, numResamples int, seed int64) (pVal float64, ciLower float64, ciUpper float64) {
	n := len(dailyICs)
	if n < 5 {
		return 0.5, 0, 0
	}
	if blockSize <= 0 || blockSize > n/2 {
		blockSize = 5 // 1 week trading block
	}
	if numResamples <= 0 {
		numResamples = 1000
	}

	rng := rand.New(rand.NewSource(seed))
	bootstrapMeans := make([]float64, numResamples)

	numBlocks := (n + blockSize - 1) / blockSize

	for r := 0; r < numResamples; r++ {
		var sum float64
		count := 0
		for b := 0; b < numBlocks; b++ {
			startIdx := rng.Intn(n - blockSize + 1)
			for j := 0; j < blockSize && count < n; j++ {
				sum += dailyICs[startIdx+j]
				count++
			}
		}
		bootstrapMeans[r] = sum / float64(count)
	}

	sort.Float64s(bootstrapMeans)

	// p-value: proportion of resamples with mean <= 0
	var nonPositiveCount int
	for _, m := range bootstrapMeans {
		if m <= 0 {
			nonPositiveCount++
		}
	}
	pVal = float64(nonPositiveCount) / float64(numResamples)

	lowerIdx := int(float64(numResamples) * 0.025)
	upperIdx := int(float64(numResamples) * 0.975)
	if upperIdx >= numResamples {
		upperIdx = numResamples - 1
	}

	ciLower = bootstrapMeans[lowerIdx]
	ciUpper = bootstrapMeans[upperIdx]

	return pVal, ciLower, ciUpper
}

// CalculateMeanStd computes sample mean and unbiased sample standard deviation.
func CalculateMeanStd(values []float64) (mean, std float64) {
	n := len(values)
	if n == 0 {
		return 0, 0
	}
	if n == 1 {
		return values[0], 0
	}

	var sum float64
	for _, v := range values {
		sum += v
	}
	mean = sum / float64(n)

	var sumSq float64
	for _, v := range values {
		d := v - mean
		sumSq += d * d
	}
	std = math.Sqrt(sumSq / float64(n-1))
	return mean, std
}

// normalCDF calculates the standard normal cumulative distribution function.
func normalCDF(x float64) float64 {
	return 0.5 * (1.0 + math.Erf(x/math.Sqrt2))
}
