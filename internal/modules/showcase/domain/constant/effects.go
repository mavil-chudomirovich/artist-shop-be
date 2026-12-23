// Package constant registers the effect identifiers accepted in showcase documents.
package constant

// Effects are registered in the client renderer; unknown IDs cannot publish.
var Effects = map[string]bool{
	"none": true, "fade": true, "slide": true, "scale": true,
	"tilt": true, "flip": true, "stack": true, "float3d": true,
	"fan": true, "deck": true, "curved": true, "fold": true,
}

// SectionEffects are layouts that arrange all selected elements in a section.
var SectionEffects = map[string]bool{"none": true, "fan": true, "deck": true, "curved": true}
