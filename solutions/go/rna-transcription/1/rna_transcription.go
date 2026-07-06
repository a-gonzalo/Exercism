package rnatranscription

import (
    "strings"
)
func ToRNA(dna string) string {
    transcriptase := func (r rune) rune {
        switch {
            case r == 'A':
            	return 'U'
            case r == 'T':
            	return 'A'
            case r == 'C':
            	return 'G'
            case r == 'G':
            	return 'C'
            default:
            	return ' '
        }
    }
	return strings.Map(transcriptase ,dna)
}
