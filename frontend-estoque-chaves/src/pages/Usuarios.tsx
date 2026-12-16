import { type FormEvent, useEffect, useState } from "react";
import { api } from "../services/api";

type Usuario = {
  id: string;
  nome: string;
  email: string;
  papel: "administrador" | "funcionario";
  ativo: boolean;
  acessoRelatorios: boolean;
};

export function Usuarios() {
  const [usuarios, setUsuarios] = useState<Usuario[]>([]);
  const [email, setEmail] = useState("");
  const [papel, setPapel] = useState<"funcionario" | "administrador">("funcionario");
  const [acessoRelatorios, setAcessoRelatorios] = useState(false);
  const [mensagem, setMensagem] = useState("");
  const [linkConvite, setLinkConvite] = useState("");

  async function carregar() {
    const response = await api.get<Usuario[]>("/usuarios");
    setUsuarios(response.data);
  }

  useEffect(() => {
    api.get<Usuario[]>("/usuarios")
      .then((response) => setUsuarios(response.data))
      .catch(() => setMensagem("Não foi possível carregar os usuários."));
  }, []);

  async function convidar(event: FormEvent) {
    event.preventDefault();
    setMensagem("");
    setLinkConvite("");
    try {
      const response = await api.post("/usuarios", {
        email,
        papel,
        acessoRelatorios,
      });
      setMensagem("Convite criado. Compartilhe este link com a pessoa convidada:");
      setLinkConvite(response.data.link);
      setEmail("");
      await carregar();
    } catch (error) {
      const mensagemErro = (error as { response?: { data?: { erro?: string } } }).response?.data?.erro;
      setMensagem(mensagemErro || "Não foi possível criar o convite.");
    }
  }

  async function atualizar(usuario: Usuario) {
    try {
      await api.patch(`/usuarios/${usuario.id}/acesso`, {
        ativo: !usuario.ativo,
        acessoRelatorios: usuario.acessoRelatorios,
      });
      await carregar();
    } catch {
      setMensagem("Não foi possível atualizar o usuário.");
    }
  }

  async function atualizarRelatorios(usuario: Usuario) {
    try {
      await api.patch(`/usuarios/${usuario.id}/acesso`, {
        ativo: usuario.ativo,
        acessoRelatorios: !usuario.acessoRelatorios,
      });
      await carregar();
    } catch {
      setMensagem("Não foi possível atualizar os relatórios.");
    }
  }

  return (
    <div className="users-page">
      <header className="users-page-heading">
        <p className="users-eyebrow">GESTÃO DA EQUIPE</p>
        <h1>Usuários e convites</h1>
      </header>
      <p className="invitation-help">
        Crie um link válido por 24 horas e compartilhe com a pessoa convidada. O convite não é enviado por e-mail automaticamente; são aceitos endereços @chipcode.com.
      </p>
      {mensagem && <div className="message">{mensagem}</div>}
      {linkConvite && (
        <p className="invitation-link">
          <a href={linkConvite}>{linkConvite}</a>
        </p>
      )}

      <form className="invitation-form" onSubmit={convidar}>
        <div className="invitation-form-heading">
          <span className="invite-form-icon" aria-hidden="true">+</span>
          <div>
            <h2>Novo convite</h2>
            <p>Defina o papel e os acessos da pessoa convidada.</p>
          </div>
        </div>
        <div className="invite-field">
          <label className="invite-section-label" htmlFor="email-convite">E-mail profissional</label>
          <input
            className="invite-email-input"
            id="email-convite"
            type="email"
            autoComplete="email"
            required
            placeholder="nome@chipcode.com"
            value={email}
            onChange={(event) => setEmail(event.target.value)}
          />
          <span className="invite-field-hint">O convite será válido por 24 horas.</span>
        </div>
        <fieldset className="invite-role-fieldset">
          <legend className="invite-section-label">Papel da conta</legend>
          <p className="invite-section-description">Escolha o nível de acesso inicial.</p>
          <div className="invite-role-options">
            <label className={`invite-role-option ${papel === "funcionario" ? "is-selected" : ""}`}>
              <input
                className="invite-role-radio"
                type="radio"
                name="papel"
                value="funcionario"
                checked={papel === "funcionario"}
                onChange={() => setPapel("funcionario")}
              />
              <span className="invite-role-content">
                <span className="invite-role-mark" aria-hidden="true">F</span>
                <span className="invite-role-text">
                  <strong>Funcionário</strong>
                  <small>Acesso operacional ao estoque.</small>
                </span>
                <span className="invite-role-check" aria-hidden="true">✓</span>
              </span>
            </label>
            <label className={`invite-role-option ${papel === "administrador" ? "is-selected" : ""}`}>
              <input
                className="invite-role-radio"
                type="radio"
                name="papel"
                value="administrador"
                checked={papel === "administrador"}
                onChange={() => setPapel("administrador")}
              />
              <span className="invite-role-content">
                <span className="invite-role-mark invite-role-mark-admin" aria-hidden="true">A</span>
                <span className="invite-role-text">
                  <strong>Administrador</strong>
                  <small>Gerencia usuários e convites.</small>
                </span>
                <span className="invite-role-check" aria-hidden="true">✓</span>
              </span>
            </label>
          </div>
        </fieldset>
        <div className="invite-report-section">
          <label className="invite-report-toggle">
            <input
              className="invite-switch-input"
              type="checkbox"
              role="switch"
              checked={acessoRelatorios}
              onChange={(event) => setAcessoRelatorios(event.target.checked)}
              aria-labelledby="invite-report-title"
              aria-describedby="invite-report-description"
            />
            <span className="invite-switch-track" aria-hidden="true"><span /></span>
            <span className="invite-report-copy">
              <strong id="invite-report-title">Acesso a relatórios</strong>
              <small id="invite-report-description">Permite visualizar a área de relatórios.</small>
            </span>
          </label>
          <span className={`invite-access-badge ${acessoRelatorios ? "is-enabled" : ""}`}>
            {acessoRelatorios ? "ATIVADO" : "DESATIVADO"}
          </span>
        </div>
        <button className="button-primary invite-submit" type="submit">Criar convite</button>
      </form>

      <table className="desktop-data-table">
        <thead>
          <tr>
            <th>Nome</th>
            <th>E-mail</th>
            <th>Papel</th>
            <th>Status</th>
            <th>Relatórios</th>
          </tr>
        </thead>
        <tbody>
          {usuarios.map((usuario) => (
            <tr key={usuario.id}>
              <td>{usuario.nome}</td>
              <td>{usuario.email}</td>
              <td>{usuario.papel}</td>
              <td>
                <button type="button" onClick={() => atualizar(usuario)}>
                  {usuario.ativo ? "Desativar" : "Ativar"}
                </button>
              </td>
              <td>
                <button type="button" onClick={() => atualizarRelatorios(usuario)}>
                  {usuario.acessoRelatorios ? "Remover acesso" : "Conceder acesso"}
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      <div className="responsive-cards">
        {usuarios.map((usuario) => (
          <article className="responsive-card" key={usuario.id}>
            <div className="responsive-card-heading">
              <div>
                <strong>{usuario.nome}</strong>
                <span>{usuario.email}</span>
              </div>
              <span className={`status ${usuario.ativo ? "normal" : "critical"}`}>
                {usuario.ativo ? "Ativo" : "Desativado"}
              </span>
            </div>
            <p>{usuario.papel === "administrador" ? "Administrador" : "Funcionário"}</p>
            <div className="responsive-card-actions">
              <button type="button" className="button-secondary" onClick={() => atualizar(usuario)}>
                {usuario.ativo ? "Desativar" : "Ativar"}
              </button>
              <button type="button" className="button-secondary" onClick={() => atualizarRelatorios(usuario)}>
                Relatórios: {usuario.acessoRelatorios ? "Sim" : "Não"}
              </button>
            </div>
          </article>
        ))}
      </div>
    </div>
  );
}
