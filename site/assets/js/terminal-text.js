// What the status command shows, copied from internal/i18n in each language. A test there fails when
// the two are different. See the accuracy rules in docs/specs/website-copy.md.
window.ELO_TERMINAL_TEXT = {
  en: {
    activeInstance: "Active instance", columns: ["FOLDER", "COMES FROM", "YOUR FILES", "STATE"], originals: ["none", "kept safe"],
    states: { missing: "missing", foreign: "changed by another program" }, info: "info:", error: "error:",
    inconsistent: "Some links do not match Elo's records. See the STATE column.",
    foreignLink: (path, target) => `${path} is a link that Elo did not create, to ${target}. Move it elsewhere and try again.`
  },
  "pt-BR": {
    activeInstance: "Instância ativa", columns: ["PASTA", "VEM DE", "SEUS ARQUIVOS", "ESTADO"], originals: ["não havia", "guardados"],
    states: { missing: "faltando", foreign: "alterado por outro programa" }, info: "info:", error: "erro:",
    inconsistent: "Algo mudou fora do Elo. A coluna ESTADO mostra onde.",
    foreignLink: (path, target) => `${path} é um link para ${target} que não foi criado pelo Elo. Mova-o para outro lugar e tente de novo.`
  }
};
