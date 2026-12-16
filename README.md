<p align="center"><img src="assets/demo.gif" alt="ARA 299 em ação" width="860"></p>
<p align="center"><img src="assets/logo.svg" alt="Logo ARA 299" width="120"></p>

# ARA 299 · Central Suprema de Comunicação

**O hub da família ARA 2xx: 97 agentes de comunicação e comunidades, num catálogo só.**

Agente local e privado que fecha a família ARA 2xx (Comunicação & Comunidades): catálogo embutido com nome e função de cada agente novo (ara201–ara299, exceto ara202 e ara225), busca sem acento por nome, função, número, linguagem ou porta, e filtro por categoria/faixa derivada. **Nota honesta:** são 97 agentes novos; ara200, ara202 e ara225 já existiam antes deste lote e não foram tocados — por isso não entram no catálogo de novos.

<p align="center"><img src="assets/print.png" alt="Print do hub premium preto com lima, azul e roxo do ARA 299" width="860"></p>

## O que faz

- Catálogo completo embutido no código (97 agentes, 10 categorias), sem consultar rede nem API.
- Busca instantânea na página e pela CLI/API, com ou sem acento (`patrimonio` acha o ara296).
- Pílulas de categoria, números grandes e cartões de vidro em preto premium com lima, azul e roxo, só em `127.0.0.1:2990`.
- Cada cartão mostra linguagem da rotação da família (Go, TypeScript, Python, Rust) e a porta local 2NN0 do agente.

## Demonstração (saída real)

```text
$ ./bin/ara299 demo
ARA 299 · Central Suprema de Comunicação — hub da família ARA 2xx
Catálogo: 97 agentes novos em 10 categorias. 97 agentes novos (ara201–ara299, exceto ara202 e ara225); ara200, ara202 e ara225 já existiam e não foram tocados.
Categorias:
  - Comunicação pessoal: 10 agentes
  - Comunidades e vizinhança: 9 agentes
  - Vínculos e mediação: 9 agentes
  - Organização coletiva: 10 agentes
  - Canais e colaboração: 10 agentes
  - Vida em grupo: 10 agentes
  - Cultura e cuidado: 10 agentes
  - Diversidade e profissões: 10 agentes
  - Educação, saúde e confiança: 10 agentes
  - Presença, memória e central: 9 agentes
Destaques do fechamento da família:
  ara291 · Desintoxicação Digital — pausas, limites e uso consciente das telas (Go, porta 2910)
  ara292 · Encontros Presenciais — transformar conexões online em encontros reais (TypeScript, porta 2920)
  ara293 · Hospitalidade & Acolhida — receber pessoas novas em grupos e eventos (Python, porta 2930)
  ara294 · Tradução Comunitária — traduções colaborativas e revisão (Rust, porta 2940)
  ara295 · Memória Coletiva — histórias orais e arquivos da comunidade (Go, porta 2950)
  ara296 · Patrimônio & Bairro — preservação da história local (TypeScript, porta 2960)
  ara297 · Futuro das Comunidades — tendências e experimentos de convivência (Python, porta 2970)
  ara298 · Cartas & Correspondências — cartas, cartões e mensagens que ficam (Rust, porta 2980)
  ara299 · Central Suprema de Comunicação — catálogo e hub da família ARA 2xx de comunicação e comunidades (Go, porta 2990)
Busque com: ./bin/ara299 buscar comunidade   ·   interface em http://127.0.0.1:2990
```

<p align="center"><img src="assets/grafico.svg" alt="Gráfico da família 2xx por categoria" width="860"></p>

## Como rodar

Requer Go 1.22+, só biblioteca padrão, zero dependências.

```sh
./bin/ara299 demo
./bin/ara299 catalogo
./bin/ara299 buscar comunidade
./bin/ara299 buscar --arquivo exemplo/busca.json
./bin/ara299 grafico assets/grafico.svg
./bin/ara299 serve   # http://127.0.0.1:2990
make check
```

## API JSON

- `GET /api/health` → `{"ok":true,"agente":"ara299","porta":2990}`
- `GET /api/demo` → contagens, categorias e nota honesta
- `GET /api/catalogo` → os 97 agentes
- `POST /api/buscar` → `{"termo":"cartas","categoria":""}` (segredos no termo são mascarados no eco)

## Testes

`go vet ./... && go test ./... -count=1` cobre catálogo completo (97, sem 200/202/225, fechamento 288–299), busca sem acento, filtro por categoria/faixa, mascaramento, gráfico determinístico e servidor.

## Privacidade

Nada sai da máquina: o catálogo vive no código e a página não carrega CDN, fonte externa nem telemetria.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
