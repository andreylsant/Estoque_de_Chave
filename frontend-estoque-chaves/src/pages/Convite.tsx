import { type FormEvent, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { api } from "../services/api";

export function Convite() {
  const { token } = useParams();
  const navigate = useNavigate();
  const [nome, setNome] = useState("");
  const [senha, setSenha] = useState("");
  const [confirmarSenha, setConfirmarSenha] = useState("");
  const [erro, setErro] = useState("");

  async function enviar(event: FormEvent) {
    event.preventDefault();
    setErro("");
    if (senha.length < 8) {
      setErro("A senha deve ter pelo menos 8 caracteres.");
      return;
    }
    if (senha !== confirmarSenha) {
      setErro("As senhas não são iguais.");
      return;
    }
    try {
      await api.post(`/convites/${token}/aceitar`, { nome, senha });
      navigate("/login");
    } catch (error) {
      const mensagem = (error as { response?: { data?: { erro?: string } } }).response?.data?.erro;
      setErro(mensagem || "Não foi possível aceitar o convite.");
    }
  }

  return (
    <div className="login-page">
      <div className="login-card">
        <h1>Criar conta</h1>
        <p>Complete seu cadastro por convite.</p>
        {erro && <div className="message erro">{erro}</div>}
        <form onSubmit={enviar}>
          <div className="form-group">
            <label htmlFor="nome">Nome</label>
            <input id="nome" value={nome} onChange={(event) => setNome(event.target.value)} />
          </div>
          <div className="form-group">
            <label htmlFor="senha">Senha</label>
            <input id="senha" type="password" value={senha} onChange={(event) => setSenha(event.target.value)} />
          </div>
          <div className="form-group">
            <label htmlFor="confirmar">Confirmar senha</label>
            <input id="confirmar" type="password" value={confirmarSenha} onChange={(event) => setConfirmarSenha(event.target.value)} />
          </div>
          <button className="button-primary login-button" type="submit">Criar conta</button>
        </form>
      </div>
    </div>
  );
}
