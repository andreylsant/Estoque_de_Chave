import { useNavigate } from "react-router-dom";

type UsuarioLocal = {
  nome?: string;
  email?: string;
  papel?: "administrador" | "funcionario";
  acessoRelatorios?: boolean;
};

function lerUsuario(): UsuarioLocal | null {
  try {
    const valor = localStorage.getItem("usuario");
    return valor ? JSON.parse(valor) as UsuarioLocal : null;
  } catch {
    return null;
  }
}

export function Perfil() {
  const navigate = useNavigate();
  const usuario = lerUsuario();

  function sair() {
    localStorage.removeItem("token");
    localStorage.removeItem("usuario");
    navigate("/login", { replace: true });
  }

  return (
    <div>
      <div className="page-title">
        <div>
          <h2>Perfil</h2>
          <p>Dados da conta atual.</p>
        </div>
      </div>
      <section className="form-card">
        <div className="form-group">
          <label>Nome</label>
          <input value={usuario?.nome || "Usuário"} readOnly />
        </div>
        <div className="form-group">
          <label>E-mail</label>
          <input value={usuario?.email || ""} readOnly />
        </div>
        <div className="form-group">
          <label>Papel</label>
          <input value={usuario?.papel === "administrador" ? "Administrador" : "Funcionário"} readOnly />
        </div>
        <div className="form-group">
          <label>Relatórios</label>
          <input value={usuario?.papel === "administrador" || usuario?.acessoRelatorios ? "Permitido" : "Não permitido"} readOnly />
        </div>
        <button type="button" className="button-secondary" onClick={sair}>Sair da conta</button>
      </section>
    </div>
  );
}
