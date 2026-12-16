interface ConfirmModalProps {
  produto: { marca: string; modelo: string };
  onConfirm: () => void;
  onClose: () => void;
}

export function ConfirmModal({ produto, onConfirm, onClose }: ConfirmModalProps) {
  return (
    <div className="modal-overlay" role="presentation" onMouseDown={(event) => event.currentTarget === event.target && onClose()}>
      <div className="stock-modal">
        <h3>Remover produto</h3>
        <p>Deseja remover {produto.marca} {produto.modelo}? Esta ação pode ser restrita posteriormente pelo histórico.</p>
        <div className="modal-actions">
          <button type="button" className="button-cancel" onClick={onClose}>Cancelar</button>
          <button type="button" className="button-confirm-remove" onClick={onConfirm}>Remover</button>
        </div>
      </div>
    </div>
  );
}
