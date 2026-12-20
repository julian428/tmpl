package template

import (
	"fmt"
	"strings"
)

const (
	splitCharacter = "_"
)

/*
takes in a file name, splits it with the split character and returns all sub spans, from front or back
Example: fileName = "tb_eth_mac_rx"
startFromFront = true -> ["tb_eth_mac_", "tb_eth_", "tb_"]
startFromFront = false -> ["_eth_mac_rx", "_mac_rx", "_rx"]
*/
func strongMatches(fileName string, startFromFront bool) []string {
	if fileName == "" {
		return []string{}
	}

	tokens := strings.Split(fileName, splitCharacter)
	matches := make([]string, len(tokens)-1)
	for i := 0; i < len(matches); i++ {
		if startFromFront {
			matches[i] = strings.Join(tokens[:len(matches)-i], splitCharacter) + splitCharacter
		} else {
			matches[i] = splitCharacter + strings.Join(tokens[i+1:], splitCharacter)
		}
	}

	return matches
}

// Emit choses a suitable template from file based on the outputPath name. Math can be full, strong, weak or none
func Emit(outputPath string, templates map[string]string) (string, error) {
	if outputPath == "" {
		return "", fmt.Errorf("template.Emit empty output path was given")
	}
	if templates == nil {
		return "", fmt.Errorf("template.Emit no templates were given")
	}

	_, outputPathBase, outputPathName, outputPathExtension := ParseFilePath(outputPath)

	// check full match
	if out, ok := templates[outputPathBase]; ok {
		return out, nil
	}

	// check strong match
	frontMatches := strongMatches(outputPathName, true)
	for _, match := range frontMatches {
		if out, ok := templates[match+outputPathExtension]; ok {
			return out, nil
		}
	}

	rearMatches := strongMatches(outputPathName, false)
	for _, match := range rearMatches {
		if out, ok := templates[match+outputPathExtension]; ok {
			return out, nil
		}
	}

	// check weak match
	if outputPathExtension == "" {
		return "", nil
	}

	if out, ok := templates[outputPathExtension]; ok {
		return out, nil
	}

	// no match
	return "", nil
}
