package claude

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Correction struct {
	Original  string `json:"original"`
	Corrected string `json:"corrected"`
	Reason    string `json:"reason"`
}

type CompactResult struct {
	WellWritten bool         `json:"well_written"`
	Polished    string       `json:"polished"`
	Corrections []Correction `json:"corrections"`
}

type VocabUpgrade struct {
	Basic   string `json:"basic"`
	Upgrade string `json:"upgrade"`
	Example string `json:"example"`
}

type FullResult struct {
	Polished           string         `json:"polished"`
	Alternative        string         `json:"alternative"`
	AlternativeStyle   string         `json:"alternative_style"`
	Corrections        []Correction   `json:"corrections"`
	VocabularyUpgrades []VocabUpgrade `json:"vocabulary_upgrades"`
	OneTip             string         `json:"one_tip"`
}

type Pattern struct {
	Pattern string `json:"pattern"`
	Example string `json:"example"`
}

type Transformation struct {
	Original string `json:"original"`
	Polished string `json:"polished"`
}

type SummaryResult struct {
	Patterns              []Pattern      `json:"patterns"`
	BestTransformation    Transformation `json:"best_transformation"`
	VocabularyToPractice  []string       `json:"vocabulary_to_practice"`
}

func EnsureBaseDir(dir string) error {
	return os.MkdirAll(dir, 0755)
}

type claudeEnvelope struct {
	StructuredOutput json.RawMessage `json:"structured_output"`
	IsError          bool            `json:"is_error"`
	Result           string          `json:"result"`
}

func runClaude(prompt, schema string) ([]byte, error) {
	cmd := exec.Command("claude", "-p", "--no-session-persistence", "--output-format", "json", "--json-schema", schema)
	cmd.Stdin = strings.NewReader(prompt)
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("claude error: %s", strings.TrimSpace(string(ee.Stderr)))
		}
		return nil, err
	}
	var envelope claudeEnvelope
	if err := json.Unmarshal(out, &envelope); err != nil {
		return nil, fmt.Errorf("parse claude envelope: %w", err)
	}
	if envelope.IsError {
		return nil, fmt.Errorf("claude returned error: %s", envelope.Result)
	}
	return envelope.StructuredOutput, nil
}

func CompactFeedback(msg string) (*CompactResult, error) {
	prompt := fmt.Sprintf(`You are an English writing coach. The user is a non-native speaker chatting with an AI coding assistant.

Evaluate this message for English writing quality:
"%s"

Rules:
- If the message is well-written (no significant issues), set well_written=true and still provide a polished version.
- Otherwise set well_written=false and list up to 3 corrections (most important only).
- The polished version should sound like how a native speaker would naturally write it — not just grammar-corrected.
- Keep corrections concise: what they wrote, the correction, and a brief reason.`, msg)

	out, err := runClaude(prompt, compactSchema)
	if err != nil {
		return nil, err
	}
	var result CompactResult
	return &result, json.Unmarshal(out, &result)
}

func FullFeedback(msg string) (*FullResult, error) {
	prompt := fmt.Sprintf(`You are an English writing coach. The user is a non-native speaker chatting with an AI coding assistant.

Give comprehensive feedback on this message:
"%s"

Instructions:
1. Polished version: rewrite in natural, fluent English — how a native speaker would say it.
2. Alternative version (optional): if there's a notably more formal or concise way, provide it with a style label.
3. Corrections: list all significant issues (original, corrected, reason).
4. Vocabulary upgrades: suggest 1-3 more natural/advanced words with example sentences.
5. One tip: one specific, actionable tip for next time.`, msg)

	out, err := runClaude(prompt, fullSchema)
	if err != nil {
		return nil, err
	}
	var result FullResult
	return &result, json.Unmarshal(out, &result)
}

func WeeklySummary(corrections string) (*SummaryResult, error) {
	prompt := fmt.Sprintf(`You are an English writing coach reviewing a week of corrections for a non-native speaker.

Below are writing corrections from the past several days:

%s

Based on these corrections:
1. Identify up to 3 recurring error patterns (with a real example from the text).
2. Pick the single best sentence transformation of the period.
3. List 3 vocabulary words or phrases the user should practice.`, corrections)

	out, err := runClaude(prompt, summarySchema)
	if err != nil {
		return nil, err
	}
	var result SummaryResult
	return &result, json.Unmarshal(out, &result)
}
