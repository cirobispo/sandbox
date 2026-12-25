package placarponto

import (
	"github.com/cirobispo/sandbox/internal/comum/placares"
	"github.com/cirobispo/sandbox/internal/comum/pontos"
	"github.com/cirobispo/sandbox/internal/comum/pontos/ponto"
)

type PlacarPonto struct {
	ponto pontos.Pontuando
	lado  placares.LadoDoPlacar
}

func New(ponto *ponto.Ponto) PlacarPonto {
	result := PlacarPonto{ponto: ponto, lado: placares.LPNulo}

	result.lado = placares.LPServico
	if ponto.LadoDoPonto() == pontos.LPOposto {
		result.lado = placares.LPOposto
		if ponto.LadoDaQuadra() == ponto.LadoDaBola() {
			result.lado = result.lado.Inverso()
		}
	}

	return result
}

func (p PlacarPonto) Tipo() placares.TipoDoPlacar {
	return placares.TPPonto
}

func (p PlacarPonto) Lado() placares.LadoDoPlacar {
	return p.lado
}

func (p PlacarPonto) Terminado() bool {
	return p.ponto.Terminado()
}
