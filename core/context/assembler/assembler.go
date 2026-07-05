package assembler

import "github.com/thinkbattleground/cce/core/model"

type SymbolContext struct {
	TargetSymbol model.Symbol         `json:"target_symbol"`
	Callers      []model.Symbol       `json:"callers"`
	Callees      []model.Symbol       `json:"callees"`
	Relations    []model.Relationship `json:"relations"`
}

// Assemble compiles context segments into a unified SymbolContext payload.
func Assemble(target model.Symbol, callers, callees []model.Symbol, relations []model.Relationship) *SymbolContext {
	return &SymbolContext{
		TargetSymbol: target,
		Callers:      callers,
		Callees:      callees,
		Relations:    relations,
	}
}
