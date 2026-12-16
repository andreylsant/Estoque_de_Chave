import type { Produto } from "../types/produto";
interface ProductTableProps {
  produtos: Produto[];
  onAdd: (produto: Produto) => void;
  onRemove: (produto: Produto) => void;
  onEdit: (produto: Produto) => void;
  onDelete: (produto: Produto) => void;
  canManage: boolean;
}

export function ProductTable({
  produtos,
  onAdd,
  onRemove,
  onEdit,
  onDelete,
  canManage,
}: ProductTableProps) {
  function menu(produto: Produto, tipo: "tabela" | "card") {
    return (
      <details className={`action-menu action-menu-${tipo}`}>
        <summary aria-label={`Ações para ${produto.marca} ${produto.modelo}`}>⋮</summary>
        <div className="action-menu-list">
          {tipo === "card" ? (
            <>
              <button type="button" onClick={() => onAdd(produto)}>Aumentar estoque</button>
              <button type="button" onClick={() => onRemove(produto)}>Diminuir estoque</button>
            </>
          ) : (
            <>
              <button type="button" onClick={() => onAdd(produto)}>Aumentar estoque</button>
              <button type="button" onClick={() => onRemove(produto)}>Diminuir estoque</button>
            </>
          )}
          {canManage && <button type="button" onClick={() => onEdit(produto)}>Editar</button>}
          {canManage && <button type="button" className="danger" onClick={() => onDelete(produto)}>Remover</button>}
        </div>
      </details>
    );
  }

  function getStockStatus(quantidade: number) {
    if (quantidade <= 100) {
      return "critical";
    }

    if (quantidade <= 200) {
      return "low";
    }

    return "normal";
  }

  function getStatusLabel(quantidade: number) {
    if (quantidade <= 100) {
      return "Crítico";
    }

    if (quantidade <= 200) {
      return "Baixo";
    }

    return "Normal";
  }

  return (
    <div className="table-container">
      <table>
        <thead>
          <tr>
            <th>Marca</th>
            <th>Modelo</th>
            <th>Quantidade</th>
            <th>Status</th>
            <th>Ação</th>
          </tr>
        </thead>

        <tbody>
          {produtos.map((produto) => {
            const status = getStockStatus(produto.quantidade);

            return (
              <tr key={produto.id}>
                <td>{produto.marca}</td>

                <td>
                  <strong>{produto.modelo}</strong>
                </td>

                <td>
                  <strong>{produto.quantidade}</strong>
                </td>

                <td>
                  <span className={`status ${status}`}>
                    {getStatusLabel(produto.quantidade)}
                  </span>
                </td>

                <td>
                  {menu(produto, "tabela")}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
      <div className="product-cards">
        {produtos.map((produto) => {
          const status = getStockStatus(produto.quantidade);
          return (
            <article className="product-card" key={produto.id}>
              <div className="product-card-heading">
                <div>
                  <strong>{produto.marca}</strong>
                  <span>{produto.modelo}</span>
                </div>
                {menu(produto, "card")}
              </div>
              <div className="product-card-values">
                <div>
                  <span>Quantidade</span>
                  <strong>{produto.quantidade}</strong>
                </div>
                <div>
                  <span>Status</span>
                  <span className={`status ${status}`}>{getStatusLabel(produto.quantidade)}</span>
                </div>
              </div>
            </article>
          );
        })}
      </div>
    </div>
  );
}