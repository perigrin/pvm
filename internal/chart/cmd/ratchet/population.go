// ABOUTME: The population (spec §9.1): the files perl accepts, less both lexer lists.
// ABOUTME: Reads the committed perl labels; a missing label is an error.

package main

import "fmt"

// inPopulation is the membership rule, shared by the population and the
// verdict keys so perl-accepted-population and perl-accepted-recognized cannot disagree.
func inPopulation(v *perlVerdict, listed bool) bool { return !v.Refused && !listed }

// perlPopulation is the files perl accepts, less the lexer-listed. A file with no perl label is an error, never a smaller population.
func perlPopulation(files []File, in verdictInputs) ([]File, error) {
	var pop []File
	for _, f := range files {
		v := in.Perl(f.Path)
		if v == nil {
			return nil, fmt.Errorf("%s has no perl label", f.Path)
		}
		if inPopulation(v, in.Excluded[f.Path]) {
			pop = append(pop, f)
		}
	}
	return pop, nil
}
