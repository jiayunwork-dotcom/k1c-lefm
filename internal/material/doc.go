// Package material defines the input model of a mode I fracture
// assessment: the crack geometry, the remote loading and the fracture
// toughness of the material. It owns the JSON loading rules, the
// physical unit conventions and the input validation, so that the
// solver in package fracture only ever sees a well-formed assessment.
package material
