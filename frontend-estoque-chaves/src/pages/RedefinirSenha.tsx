import { type FormEvent, useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { api } from "../services/api";

export function RedefinirSenha() {
  const [searchParams] = useSearchParams();
  const [senha, setSenha] = useState("");
  const [concluido, setConcluido] = useState(false);
  const [erro, setErro] = useState("");

  async function handleSubmit(event: FormEvent) {
    event.preventDefault();
    setErro("");
    try {
      await api.post("/redefinir-senha", {
        token: searchParams.get("token") ?? "",
        senha,
      });
      setConcluido(true);
    } catch {
      setErro("Não foi possível redefinir a senha. Solicite um novo link de recuperação.");
    }
  }

  return (
    <div className="login-page">
      <div className="login-card">
        <div className="login-logo">🔑</div>
        <h1>Redefinir senha</h1>
        {concluido ? (
          <p>Senha redefinida com sucesso. Você já pode entrar novamente.</p>
        ) : (
          <>
            <p>Informe uma nova senha com pelo menos 8 caracteres.</p>
            <form onSubmit={handleSubmit}>
              <div className="form-group">
                <label htmlFor="senha">Nova senha</label>
                <input
                  id="senha"
                  type="password"
                  autoComplete="new-password"
                  minLength={8}
                  required
                  value={senha}
                  onChange={(event) => setSenha(event.target.value)}
                />
              </div>
              {erro && <p role="alert">{erro}</p>}
              <button className="button-primary login-button" type="submit">
                Salvar nova senha
              </button>
            </form>
          </>
        )}
        <div className="login-links">
          <Link to="/login">Voltar para o login</Link>
        </div>
      </div>
    </div>
  );
}
