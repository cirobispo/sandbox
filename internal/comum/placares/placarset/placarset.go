package placarset

import (
	"errors"

	"github.com/cirobispo/sandbox/internal/comum/placares"
	"github.com/cirobispo/sandbox/internal/comum/turnos"
)

type AoMudarPlacar func(placarA, placarB int, tieBreak, terminado bool)
type ParamOption func(s *PlacarSet)

type PlacarSet struct {
	ladoInicio           turnos.Lado
	maiorEmpate          int
	jogosConfirmaVitoria int
	placarA, placarB     int

	eventosAoMudarPlacar []AoMudarPlacar
}

func SetPadrao(ladoInicio turnos.Lado) ParamOption {
	return func(score *PlacarSet) {
		score.ladoInicio = ladoInicio
		score.maiorEmpate = 6
		score.jogosConfirmaVitoria = 2
	}
}

func TamanhoVantagemETieBreak(ladoInicio turnos.Lado, tamanho int, jogoDecisivo, tieBreakNoMaiorEmpate bool) ParamOption {
	return func(placar *PlacarSet) {
		placar.ladoInicio = ladoInicio
		placar.maiorEmpate = tamanho
		placar.jogosConfirmaVitoria = 2
		if jogoDecisivo {
			placar.jogosConfirmaVitoria--
		}
	}
}

func New(param ParamOption) PlacarSet {
	result := PlacarSet{
		placarA:              0,
		placarB:              0,
		eventosAoMudarPlacar: make([]AoMudarPlacar, 0),
	}

	if param != nil {
		param(&result)
	}

	return result
}

func (s PlacarSet) executarAoMudarPlacar(placarA, placarB int) {
	done, isTieBreak := s.Terminado(), s.IsTieBreak()
	for i := range s.eventosAoMudarPlacar {
		event := s.eventosAoMudarPlacar[i]
		event(placarA, placarB, isTieBreak, done)
	}
}

func (s *PlacarSet) placares() (*int, *int) {
	sA, sB := &s.placarA, &s.placarB
	if s.ladoInicio == turnos.LadoB {
		sA, sB = &s.placarB, &s.placarA
	}

	return sA, sB
}

func (s *PlacarSet) AdicionarAoMudarPlacar(event AoMudarPlacar) {
	s.eventosAoMudarPlacar = append(s.eventosAoMudarPlacar, event)
}

func (s PlacarSet) verificarEstado(placar placares.EstadoEParametroPlacar) error {
	if s.Terminado() {
		return errors.New("Set já terminado")
	}

	if placar.Tipo() != placares.TPJogo {
		return errors.New("Esse placar não é placar de jogo.")
	}

	if !placar.Terminado() {
		return errors.New("Esse jogo não foi terminado.")
	}

	return nil
}

func (s *PlacarSet) AdicionarPlacar(placar placares.EstadoEParametroPlacar) error {
	if err := s.verificarEstado(placar); err != nil {
		return err
	}

	sA, sB := s.placares()
	sideToAdd := sA

	if placar.Lado() == placares.LPOposto {
		sideToAdd = sB
	}

	*sideToAdd += 1
	s.executarAoMudarPlacar(s.placarA, s.placarB)
	return nil
}

func (s PlacarSet) Resultado() (int, int) {
	return s.placarA, s.placarB
}

func (s PlacarSet) Lado() placares.LadoDoPlacar {
	return placares.Lado(s)
}

func (s PlacarSet) Tipo() placares.TipoDoPlacar {
	return placares.TPSet
}

func (s PlacarSet) Terminado() bool {
	sA, sB := s.Resultado()

	diff := s.jogosConfirmaVitoria
	if sA > s.maiorEmpate || sB > s.maiorEmpate {
		diff = 1
	}

	sideAWins := (sA >= s.maiorEmpate && sA-sB >= diff)
	sideBWins := (sB >= s.maiorEmpate && sB-sA >= diff)
	result := sideAWins || sideBWins

	return result
}

func (s PlacarSet) IsTieBreak() bool {
	sA, sB := s.Resultado()
	tie := s.maiorEmpate
	if s.jogosConfirmaVitoria == 1 {
		tie = s.maiorEmpate - 1
	}
	result := (sA >= tie && sB >= tie)

	return result
}
