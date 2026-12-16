import { useEffect, useState } from "react";
import { buscarRelatorioEstoque } from "../services/produtoService";
import type { Produto } from "../types/produto";

export function Relatorios() {
  const [produtos, setProdutos] = useState<Produto[]>([]);

  useEffect(() => {
    buscarRelatorioEstoque()
      .then(setProdutos)
      .catch((error) => {
        console.error("Erro ao buscar produtos:", error);
      });
  }, []);

  const total = produtos.reduce(
    (soma, produto) => soma + produto.quantidade,
    0
  );

  const baixo = produtos.filter(
    (produto) => produto.quantidade <= 200
  );

  function exportarCSV() {
    const header = "Marca,Modelo,Quantidade\n";
    const escaparCSV = (valor: string | number) =>
      `"${String(valor).replaceAll('"', '""')}"`;
    const rows = produtos
      .map(
        (produto) =>
          `${escaparCSV(produto.marca)},${escaparCSV(produto.modelo)},${escaparCSV(produto.quantidade)}`
      )
      .join("\n");

    const blob = new Blob([header + rows], {
      type: "text/csv;charset=utf-8;",
    });

    const url = URL.createObjectURL(blob);

    const link = document.createElement("a");

    link.href = url;
    link.download = "relatorio-estoque.csv";

    link.click();

    URL.revokeObjectURL(url);
  }

  return (
    <div>
      <div className="page-title">
        <div>
          <h2>Relatórios</h2>
          <p>
            Informações gerais do estoque.
          </p>
        </div>

        <button
          className="button-primary"
          onClick={exportarCSV}
        >
          Exportar CSV
        </button>
      </div>

      <div className="cards-grid">
        <div className="report-card">
          <span>Total de chaves</span>
          <strong>{total}</strong>
        </div>

        <div className="report-card">
          <span>Produtos cadastrados</span>
          <strong>{produtos.length}</strong>
        </div>

        <div className="report-card">
          <span>Estoque baixo</span>
          <strong>{baixo.length}</strong>
        </div>
      </div>

      <div className="section-header">
        <h3>Produtos com estoque baixo</h3>
      </div>

      <div className="table-container">
        <table>
          <thead>
            <tr>
              <th>Marca</th>
              <th>Modelo</th>
              <th>Quantidade</th>
            </tr>
          </thead>

          <tbody>
            {baixo.map((produto) => (
              <tr key={produto.id}>
                <td>{produto.marca}</td>
                <td>{produto.modelo}</td>
                <td>{produto.quantidade}</td>
              </tr>
            ))}
          </tbody>
        </table>
        <div className="responsive-cards">
          {baixo.map((produto) => (
            <article className="responsive-card" key={produto.id}>
              <div className="responsive-card-heading">
                <div>
                  <strong>{produto.marca}</strong>
                  <span>{produto.modelo}</span>
                </div>
                <span className="status low">{produto.quantidade}</span>
              </div>
            </article>
          ))}
        </div>
      </div>
    </div>
  );
}