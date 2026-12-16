import { type FormEvent, useState } from "react";
import type { Produto } from "../types/produto";

interface ProductModalProps {
  produto: Produto;
  onConfirm: (produto: Produto) => void;
  onClose: () => void;
}

export function ProductModal({ produto, onConfirm, onClose }: ProductModalProps) {
  const [marca, setMarca] = useState(produto.marca);
  const [modelo, setModelo] = useState(produto.modelo);
  const [quantidade, setQuantidade] = useState(String(produto.quantidade));
  const [erro, setErro] = useState("");

  function confirmar(event: FormEvent) {
    event.preventDefault();
    const quantidadeNumero = Number(quantidade);
    if (!marca.trim() || !modelo.trim()) {
      setErro("Marca e modelo são obrigatórios.");
      return;
    }
    if (!Number.isInteger(quantidadeNumero) || quantidadeNumero < 0) {
      setErro("Digite uma quantidade válida.");
      return;
    }
    onConfirm({
      ...produto,
      marca: marca.trim(),
      modelo: modelo.trim(),
      quantidade: quantidadeNumero,
    });
  }

  return (
    <div className="modal-overlay" role="presentation" onMouseDown={(event) => event.currentTarget === event.target && onClose()}>
      <form className="stock-modal" onSubmit={confirmar} noValidate>
        <h3>Editar produto</h3>
        <div className="form-group">
          <label htmlFor="editar-marca">Marca</label>
          <input id="editar-marca" value={marca} onChange={(event) => setMarca(event.target.value)} />
        </div>
        <div className="form-group">
          <label htmlFor="editar-modelo">Modelo</label>
          <input id="editar-modelo" value={modelo} onChange={(event) => setModelo(event.target.value)} />
        </div>
        <div className="form-group">
          <label htmlFor="editar-quantidade">Quantidade</label>
          <input id="editar-quantidade" type="number" min="0" value={quantidade} onChange={(event) => setQuantidade(event.target.value)} />
        </div>
        {erro && <div className="message error">{erro}</div>}
        <div className="modal-actions">
          <button type="button" className="button-cancel" onClick={onClose}>Cancelar</button>
          <button type="submit" className="button-confirm-add">Salvar</button>
        </div>
      </form>
    </div>
  );
}
