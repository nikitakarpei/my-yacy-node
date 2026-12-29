package searchresults

import "github.com/nikitakarpei/yacy-rwi-node/canonicalurl"

type SourceResults struct {
	Source  string
	Results []Result
}

type MergedResult struct {
	Title      string
	Address    string
	Snippet    string
	Placements []Placement
}

type Placement struct {
	Result   Result
	Source   string
	Position int
}

func MergedResultsFrom(resultsOfSources []SourceResults) []MergedResult {
	var mergedResults []MergedResult
	indexesByAddress := map[string]int{}
	for _, placement := range alternatingPlacementsIn(resultsOfSources) {
		address := comparableAddressOf(placement.Result)
		index, merged := indexesByAddress[address]
		if !merged {
			indexesByAddress[address] = len(mergedResults)
			mergedResults = append(mergedResults, mergedResultFrom(placement))
			continue
		}
		mergedResults[index].add(placement)
	}
	return mergedResults
}

func alternatingPlacementsIn(resultsOfSources []SourceResults) []Placement {
	var placements []Placement
	for index, isLast := 0, false; !isLast; index++ {
		isLast = true
		for _, sourceResults := range resultsOfSources {
			if index < len(sourceResults.Results) {
				isLast = false
				placements = append(placements, Placement{
					Result:   sourceResults.Results[index],
					Source:   sourceResults.Source,
					Position: index + 1,
				})
			}
		}
	}
	return placements
}

func comparableAddressOf(result Result) string {
	canonicalURL, err := canonicalurl.CanonicalURLOf(result.Address)
	if err != nil {
		return result.Address
	}
	return canonicalURL.String()
}

func mergedResultFrom(placement Placement) MergedResult {
	return MergedResult{
		Title:      placement.Result.Title,
		Address:    placement.Result.Address,
		Snippet:    placement.Result.Snippet,
		Placements: []Placement{placement},
	}
}

func (r *MergedResult) add(placement Placement) {
	for _, earlierPlacement := range r.Placements {
		if earlierPlacement.Source == placement.Source {
			return
		}
	}
	r.Placements = append(r.Placements, placement)
	if r.Title == "" {
		r.Title = placement.Result.Title
	}
	if r.Snippet == "" {
		r.Snippet = placement.Result.Snippet
	}
}
