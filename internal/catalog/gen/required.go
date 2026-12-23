package gen

import (
	"fmt"
	"regexp"
	"slices"

	"github.com/douhashi/kie-ai-cli/internal/catalog"
)

// kie.ai says in prose that some properties must be sent on every request
// while leaving them out of the request body's required list. The two
// statements disagree, and only the API can settle which one is right: asked
// without such a property, some endpoints have refused the request and others
// carried it out (#33).
//
// The prose is therefore read only to *detect* a disagreement. What to do
// about each one is pinned in measured, with the request that decided it, and
// a disagreement nobody has measured fails the generation instead of being
// guessed at, for the same reason every other hand-kept table in the
// generator fails loudly: a table nothing forces anyone to update goes stale
// in silence.
//
// Guessing is refused because the two ways of being wrong are not symmetric.
// A required property left optional surfaces as kie.ai's own 422, which costs
// nothing and names the field. An optional one made required has the CLI
// refuse a request kie.ai would have taken, and nothing tells the user that
// the model does not actually want it.

// unconditionalRequired matches a description that says the property is needed
// on every request, with no condition attached. It is deliberately narrower
// than the word "required": across the catalogue, 28 further properties say
// they are required only in a mode ("Required when `defaultParamFlag` is
// `true`", "Required in Custom Mode") or sit in a Market schema that lists
// nothing as required at all (#35).
var unconditionalRequired = regexp.MustCompile(`(?i)required for all\b`)

// UnconditionallyRequired reports whether a property description states,
// without condition, that the property must be supplied. It is exported so
// that the catalog's own invariant test reads the descriptions by the same
// rule the generator does.
func UnconditionallyRequired(description string) bool {
	return unconditionalRequired.MatchString(description)
}

// modelProperty names one property of one model, which is the scope a
// measurement has: the same field name means different things elsewhere.
type modelProperty struct{ model, property string }

// measured records what kie.ai did with a request that left the property out:
// true where it refused it, false where it carried it out. Every entry is a
// request that was really made, on the date given, because kie.ai may change
// its answer -- and then this table is wrong rather than merely old.
//
// The answer is the authority in both directions, whatever the description
// says: true adds the property to a required list that leaves it out, and
// false takes it off one that lists it, since upstream over-requires as well
// as under-requires (#69).
//
// Each entry holds for every request, so a property required only for some
// value of another one cannot be written here; the pre-submit check has no way
// to say "required when" either. Such a property stays optional, and kie.ai's
// own 422 names it when it is missing.
var measured = map[modelProperty]bool{
	// Listed as required at the root, but only type split_stem_advanced uses
	// it. Sent with type separate_vocal and no stem_name, the request was
	// taken and the task reached SUCCESS for 10 credits. With type
	// split_stem_advanced and no stem_name it answered 422 "stemName cannot be
	// empty when type is split-stem-advanced." and created no task: that
	// condition is left to kie.ai, per the comment above. #69, 2026-09-20.
	{"ai-music-api/separate-vocals", "stem_name"}: false,
	// Its page began listing image_urls as required, while describing
	// first_frame_url as something that can be "sent on its own". An empty
	// input had already been answered with a taskId (see
	// measuredInputRequired), so the list over-requires and would have the CLI
	// refuse the first_frame_url request the page offers. Not measured again
	// since the page changed. #35, 2026-08-24; #86.
	{"grok-imagine-video-1-5-preview", "image_urls"}: false,
	// Both carry a default voice, which kie.ai does not fill in. With text
	// alone the TTS answered 422 "voiceId cannot be empty", though neither its
	// required list nor the description says so. With a dialogue item carrying
	// no voice the dialogue model answered code 500 "dialogue.0.voice is
	// required", as its item schema already says. Neither created a task.
	// #36, #70, 2026-09-20.
	//
	// The dialogue's voice sits in an array item, which the pre-submit check
	// does not read, so there it only keeps the catalog saying so.
	{"elevenlabs/text-to-speech-turbo-2-5", "voice"}: true,
	{"elevenlabs/text-to-dialogue-v3", "voice"}:      true,
}

// MeasuredRequired reports what was measured for one property of one model:
// whether kie.ai refused a request without it, and whether it was measured at
// all.
func MeasuredRequired(model, property string) (required, pinned bool) {
	required, pinned = measured[modelProperty{model, property}]
	return required, pinned
}

// A Market schema may name nothing as required at all: not the root object,
// and not any of the alternatives offered beside it. Eleven of the catalog's
// schemas take that shape, and for five of them it is only apparent -- their
// oneOf branches do the requiring -- but the remaining six leave `task run`
// with nothing to check a request against and say nothing about what the model
// needs (#35).
//
// What those models really insist on is settled the same way as above and
// recorded keyed by model rather than by property, as the alternatives a
// request may choose between: each is a list of what that alternative has to
// carry, and one complete alternative is enough. A single alternative is
// written as the root's required list, several as anyOf branches that do
// nothing but require, and none at all is the measured answer that the
// endpoint takes a request carrying nothing.
//
// Unlike a disagreement, one of these that nobody has measured does not fail
// the generation. Requiring nothing is the ordinary shape of a Market schema
// rather than two upstream statements contradicting each other, Market models
// turn over quickly, and stopping the crawl over one would hold the whole
// catalog back until somebody has paid for a measurement. Leaving the list
// empty errs the same way as leaving a required property optional: kie.ai
// answers with the 422 that names what is missing, at no charge. So the
// unmeasured models are reported instead -- see UnmeasuredInputRequired --
// and the report rides in the pull request the scheduled crawl opens.
var measuredInputRequired = map[string][][]string{
	// All four answered a request whose only field was an unreachable
	// first_frame_url with a taskId, so neither the prompt nor the
	// aspect_ratio their pages call a "Required field." is one: the task was
	// created, failed fetching the image, and every credit held for it was
	// given back. Asked with an empty input they answer 422 "Please fill in
	// the text prompt or image, video, or audio": any one of those will do.
	// #35, 2026-08-24; the alternation #43.
	//
	// Only the prompt and first_frame_url alternatives were measured. The
	// other media are listed on the strength of that message, because leaving
	// one out would have the CLI refuse a request kie.ai takes, while listing
	// one it does not accept costs no more than its 422.
	"bytedance/seedance-2":   seedance2Alternatives,
	"bytedance/seedance-2-5": seedance2Alternatives,
	// Its page spells the property "reference_video_urls " with a trailing
	// blank. Sent alone under that name it drew the empty-input 422, and under
	// the trimmed name it created a task, which then failed fetching the
	// unreachable video; the parser trims the name to match. #60, 2026-09-19.
	"bytedance/seedance-2-fast": seedance2Alternatives,
	"bytedance/seedance-2-mini": seedance2Alternatives,
	// Both took an empty input object and answered with a taskId, so there
	// is nothing a caller has to supply. Each task then failed upstream, one
	// giving back all 14.4 credits held for it and the other all but 2.0.
	// #35, 2026-08-24.
	"grok-imagine-video-1-5-preview": {},
	"grok-imagine/image-to-video":    {},
}

// seedance2Alternatives are the text prompt and each of the media the seedance
// 2 models take, any one of which is a request they accept.
var seedance2Alternatives = [][]string{
	{"prompt"}, {"first_frame_url"}, {"last_frame_url"},
	{"reference_image_urls"}, {"reference_video_urls"}, {"reference_audio_urls"},
}

// MeasuredInputRequired reports the alternatives a request may choose between
// for a model whose input schema requires nothing, and whether anyone has
// measured them.
func MeasuredInputRequired(model string) (alternatives [][]string, pinned bool) {
	alternatives, pinned = measuredInputRequired[model]
	return alternatives, pinned
}

// RequiresNothing reports whether an input schema names no required property
// anywhere a caller could satisfy: neither the root object nor any of the
// alternatives beside it.
//
// oneOf and anyOf are the two the CLI reads as alternatives when it validates
// a request, so they are the two that count as declaring a requirement here.
func RequiresNothing(input map[string]any) bool {
	if len(requiredNames(input)) > 0 {
		return false
	}
	for _, keyword := range []string{"oneOf", "anyOf"} {
		members, _ := input[keyword].([]any)
		for _, member := range members {
			object, ok := member.(map[string]any)
			if ok && len(requiredNames(object)) > 0 {
				return false
			}
		}
	}
	return true
}

// UnmeasuredInputRequired names the models whose input schema requires nothing
// and whose requirements nobody has measured, sorted. Those are the models
// `task run` submits without checking anything first, so somebody has to be
// told which they are.
func UnmeasuredInputRequired(models []catalog.Model) []string {
	var out []string
	for _, model := range models {
		if _, pinned := MeasuredInputRequired(model.ID); pinned {
			continue
		}
		if RequiresNothing(model.Input) {
			out = append(out, model.ID)
		}
	}
	slices.Sort(out)
	return out
}

// correctRequired brings the input schema's required lists into line with the
// measurements, and reports every disagreement that has none.
func correctRequired(model string, input map[string]any) error {
	var unmeasured []string
	correctObject(model, input, &unmeasured)
	// After the descriptions, because a correction they call for leaves the
	// schema requiring something and so no longer silent.
	if err := applyMeasuredInputRequired(model, input); err != nil {
		return err
	}
	if len(unmeasured) == 0 {
		return nil
	}
	slices.Sort(unmeasured)
	return fmt.Errorf(
		"%s: described as required for every request but left out of required, and not measured: %v; send the request without it, and add what kie.ai answers to measured in internal/catalog/gen/required.go",
		model, unmeasured)
}

// applyMeasuredInputRequired puts the measured requirements on a schema that
// declares none of its own. A model nobody has measured is left as it is, and
// so is one measured to take a request that carries nothing: an empty required
// list is the same schema as no required list, and writing one would move a
// line of the catalog for no change in meaning.
//
// A measurement the schema cannot hold fails the generation: a name it does
// not declare is one the CLI would refuse to send, and alternatives it already
// offers would be read together with the measured ones as a single choice.
func applyMeasuredInputRequired(model string, input map[string]any) error {
	if !RequiresNothing(input) {
		return nil
	}
	alternatives, pinned := MeasuredInputRequired(model)
	if !pinned || len(alternatives) == 0 {
		return nil
	}
	properties, _ := input["properties"].(map[string]any)
	for _, alternative := range alternatives {
		for _, name := range alternative {
			if _, ok := properties[name]; !ok {
				return fmt.Errorf("%s: measured to need %q, which its input schema does not declare; correct measuredInputRequired in internal/catalog/gen/required.go", model, name)
			}
		}
	}
	if len(alternatives) == 1 {
		input["required"] = sortedRequired(alternatives[0])
		return nil
	}
	for _, keyword := range []string{"oneOf", "anyOf"} {
		if _, ok := input[keyword]; ok {
			return fmt.Errorf("%s: measured to need one of several alternatives, but its input schema already offers %s; decide how the two combine in internal/catalog/gen/required.go", model, keyword)
		}
	}
	branches := make([]any, len(alternatives))
	for i, alternative := range alternatives {
		branches[i] = map[string]any{"required": sortedRequired(alternative)}
	}
	input["anyOf"] = branches
	return nil
}

// correctObject walks one object schema and the schemas below it, which is
// where a property nested in an array item or a oneOf branch is reached. It
// takes off the required list what kie.ai was measured to do without, adds
// what kie.ai was measured to refuse without, and reports what a description
// calls for that nobody has measured.
func correctObject(model string, schema map[string]any, unmeasured *[]string) {
	properties, _ := schema["properties"].(map[string]any)
	listed := requiredNames(schema)
	kept := slices.DeleteFunc(slices.Clone(listed), func(name string) bool {
		required, pinned := MeasuredRequired(model, name)
		return pinned && !required
	})
	var add []string
	for name, raw := range properties {
		property, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		correctObject(model, property, unmeasured)
		if slices.Contains(listed, name) {
			continue
		}
		if required, pinned := MeasuredRequired(model, name); pinned {
			if required {
				add = append(add, name)
			}
			continue
		}
		if description, _ := property["description"].(string); UnconditionallyRequired(description) {
			*unmeasured = append(*unmeasured, name)
		}
	}
	// Nothing changed leaves the list byte-identical, and nothing left drops
	// it, since an empty list says the same as none.
	switch {
	case len(add) == 0 && len(kept) == len(listed):
	case len(add) == 0 && len(kept) == 0:
		delete(schema, "required")
	default:
		schema["required"] = sortedRequired(append(kept, add...))
	}
	for _, keyword := range []string{"oneOf", "anyOf", "allOf"} {
		members, _ := schema[keyword].([]any)
		for _, member := range members {
			if object, ok := member.(map[string]any); ok {
				correctObject(model, object, unmeasured)
			}
		}
	}
	if items, ok := schema["items"].(map[string]any); ok {
		correctObject(model, items, unmeasured)
	}
}

func requiredNames(schema map[string]any) []string {
	raw, _ := schema["required"].([]any)
	names := make([]string, 0, len(raw))
	for _, value := range raw {
		if name, ok := value.(string); ok {
			names = append(names, name)
		}
	}
	return names
}

// sortedRequired renders the list the way the resolved schema already holds
// it: sorted and without repetition, so that the generated catalog stays
// byte-identical between runs. It sorts a copy, so that a list read from a
// measurement table is not reordered in place.
func sortedRequired(names []string) []any {
	names = slices.Compact(slices.Sorted(slices.Values(names)))
	out := make([]any, len(names))
	for i, name := range names {
		out[i] = name
	}
	return out
}
