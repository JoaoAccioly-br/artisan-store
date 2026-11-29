# ADR-004: Modelo Híbrido de Estoque, Lotes de Produção e Reserva com TTL

- **Status:** Aceito
- **Data:** 2026-11-15 (atualizado em 2026-11-28)

## Contexto

Em uma doceria real, existem dois fluxos de produção distintos:
1. **Pronta-entrega / vitrine** (ex.: brigadeiros, fatias de torta, bolos de pote): produzidos em fornadas/lotes que consomem insumos antes da venda e geram estoque do produto pronto por variante.
2. **Sob encomenda** (ex.: bolos decorados agendados): produzidos apenas após o pedido, consumindo os insumos da ficha técnica diretamente.

Além disso, no checkout online via Pix, há um intervalo entre a criação do pedido e a confirmação do pagamento pelo webhook. Sem reserva, dois clientes podem comprar o último item simultaneamente; sem expiração, um cliente que abandona o Pix trava o estoque indefinidamente.

## Decisão

1. **Estoque Híbrido por Tipo de Produto (`pronta_entrega` vs. `sob_encomenda`)**:
   - Variantes (`ProductVariant`) de pronta-entrega mantêm `current_stock` e `reserved_stock`, abastecidos via registros de `ProductionBatch` (que baixam `materials` conforme a `recipe` em transação única).
   - Variantes `sob_encomenda` mantêm `current_stock = 0` e `reserved_stock = 0` na variante e reservam/consomem diretamente os `materials` da `recipe`.
2. **Aritmética de Ponto Fixo e Precisão Arbitrária em Custos**:
   - Quantidades de insumos são armazenadas como `BIGINT` em milésimos da unidade base (`*_milli`, escala `10⁻³`, ex.: `1500` para `1,5 kg` ou `1,5 un`).
   - Custos unitários médios de insumos são armazenados como `BIGINT` em micro-centavos (`avg_unit_cost_micro_cents`, escala `10⁻⁶` centavo por unidade base), permitindo custo médio ponderado preciso mesmo em frações pequenas de compra.
   - O cálculo de custo de lotes (`ProductionBatch`) acumula termos com `math/big` (`*big.Int`) e aplica arredondamento *half-up* para centavos inteiros (`unit_cost_cents`), eliminando erros de ponto flutuante e risco de overflow de `int64`.
3. **Auditoria de Movimentações (`stock_movements`) e Origem Automatizada**:
   - Toda alteração de saldo registra uma movimentação imutável em `stock_movements`.
   - A coluna `created_by` referencia `users(id)` de forma opcional (`NULL` permitido) para suportar movimentações geradas por processos automatizados na Fase 5 (webhook Pix e worker de expiração de reservas), exibidas como `"Sistema"` nas listagens administrativas.
4. **Ordem Canônica de Locks Pessimistas (Prevenção de Deadlocks)**:
   - Operações transacionais que bloqueiam múltiplas tabelas seguem estritamente a ordem: `products` → `product_variants` (ordenados por `id ASC`) → `recipes` → `materials` (sempre ordenados por `id ASC`, usando `FOR KEY SHARE` em validação de receita, `FOR NO KEY UPDATE` em consumo de lote e `FOR UPDATE` em remoção/alteração estrutural).
5. **Reserva na Criação + Baixa na Confirmação + Worker TTL (Fase 5)**:
   - Ao criar um pedido (`novo`), o saldo necessário é incrementado em `reserved_stock` (validando `current_stock - reserved_stock >= qtd` com lock pessimista).
   - Pedidos com `payment_method = pix_online` recebem `reservation_expires_at = now() + 15m`. Um worker periódico na API cancela pedidos expirados, libera a reserva e notifica via SSE (`order.expired`).
   - Na confirmação do pedido (webhook Pix ou aceite manual em pedidos com pagamento na entrega/retirada), a reserva é convertida em baixa definitiva gerando `stock_movements`.
6. **Snapshot de Custo no `OrderItem` (Fase 5)**:
   - Cada item congela `price_snapshot_cents` e `unit_cost_snapshot_cents` (calculado da receita com o `avg_unit_cost_micro_cents` vigente no momento do pedido) para que o relatório de margem bruta histórica seja fiel mesmo após reajustes de insumos.

## Consequências

- **Positivas:** reflete fielmente a operação real de uma doceria; evita overselling e deadlocks em concorrência; garante precisão monetária sem `float64`; preserva integridade financeira histórica.
- **Negativas / Trade-offs:** exige disciplina na conversão entre ponto fixo (`_milli` / `micro_cents`) e unidades de exibição na camada de apresentação, além de testes de concorrência rigorosos nas Fases 4 e 5.
