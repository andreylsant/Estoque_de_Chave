import { NavLink } from "react-router-dom";

type UsuarioLocal = {
  nome?: string;
  papel?: "administrador" | "funcionario";
};

function lerUsuario(): UsuarioLocal | null {
  try {
    const valor = localStorage.getItem("usuario");
    return valor ? JSON.parse(valor) as UsuarioLocal : null;
  } catch {
    return null;
  }
}

export function Header() {
  const usuario = lerUsuario();
  const nome = usuario?.nome || "Usuário";
  const papel = usuario?.papel === "administrador" ? "Administrador" : "Funcionário";

  return (
    <header className="header">
      <label className="header-search">
        <span>⌕</span>
        <input placeholder="Pesquisar no estoque..." />
      </label>
      <div className="header-actions">
        <div className="header-icon">☼</div>
        <span>♧</span>
        <NavLink className="user-info" to="/perfil" aria-label="Abrir perfil">
          <div className="avatar">{nome.charAt(0).toUpperCase()}</div>
          <div><strong>{papel}</strong><span>{nome}</span></div>
        </NavLink>
      </div>
    </header>
  );
}
