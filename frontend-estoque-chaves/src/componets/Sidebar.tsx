import { useEffect, useRef, useState } from "react";
import { NavLink } from "react-router-dom";
const links = [
  { section: "VISÃO GERAL", items: [{ to: "/dashboard", icon: "▦", label: "Dashboard" }] },
  { section: "ESTOQUE & CATÁLOGO", items: [{ to: "/estoque", icon: "◇", label: "Produtos" }, { to: "/produtos/novo", icon: "＋", label: "Cadastrar chave" }] },
  { section: "OPERAÇÕES", items: [{ to: "/pedidos", icon: "🛒", label: "Pedidos" }, { to: "/relatorios", icon: "▤", label: "Relatórios" }] },
];

function usuarioAtual() {
  try {
    const valor = localStorage.getItem("usuario");
    return valor ? JSON.parse(valor) as { papel?: string; acessoRelatorios?: boolean } : null;
  } catch {
    return null;
  }
}

function usuarioComRelatorio(usuario: { papel?: string; acessoRelatorios?: boolean } | null) {
  return usuario?.papel === "administrador" || usuario?.acessoRelatorios === true;
}

export function Sidebar() {
  const [configAberta, setConfigAberta] = useState(false);
  const botaoFecharRef = useRef<HTMLButtonElement>(null);
  const usuario = usuarioAtual();
  const administrador = usuario?.papel === "administrador";
  const podeVerRelatorios = usuarioComRelatorio(usuario);
  const itensEstoque = administrador
    ? { section: "ESTOQUE & CATÁLOGO", items: [
        { to: "/estoque", icon: "◇", label: "Estoque" },
        { to: "/produtos/novo", icon: "＋", label: "Cadastrar chave" },
      ] }
    : { section: "ESTOQUE & CATÁLOGO", items: [{ to: "/estoque", icon: "◇", label: "Estoque" }] };
  const secoes = [
    links[0],
    itensEstoque,
    {
      section: "OPERAÇÕES",
      items: [
        { to: "/pedidos", icon: "🛒", label: "Pedidos" },
        ...(usuarioComRelatorio(usuario) ? [{ to: "/relatorios", icon: "▤", label: "Relatórios" }] : []),
      ],
    },
    ...(administrador
      ? [{ section: "ADMINISTRADOR", items: [{ to: "/usuarios", icon: "♙", label: "Usuários e convites" }] }]
      : []),
    { section: "CONTA", items: [{ to: "/perfil", icon: "●", label: "Perfil" }] },
  ];

  useEffect(() => {
    if (!configAberta) {
      return;
    }

    const overflowAnterior = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    botaoFecharRef.current?.focus();
    const fecharComEscape = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        setConfigAberta(false);
      }
    };
    document.addEventListener("keydown", fecharComEscape);

    return () => {
      document.body.style.overflow = overflowAnterior;
      document.removeEventListener("keydown", fecharComEscape);
    };
  }, [configAberta]);

  return (
    <>
      <aside className="sidebar">
        <div className="logo">
          <div className="logo-icon">🔑</div>
          <div><strong>KeyStock</strong><span>GESTÃO INTELIGENTE</span></div>
        </div>
        <nav className="menu">
          {secoes.map((group) => (
            <div key={group.section}>
              <div className="menu-label">{group.section}</div>
              {group.items.map((item) => (
                <NavLink key={item.to} to={item.to}>
                  <span>{item.icon}</span>{item.label}
                </NavLink>
              ))}
            </div>
          ))}
        </nav>
        <div className="sidebar-footer">Sistema de estoque<small>KeyStock · v2.0.0</small></div>
      </aside>

      <nav
        className="mobile-nav"
        aria-label="Navegação principal"
        style={{ gridTemplateColumns: `repeat(${podeVerRelatorios ? 5 : 4}, 1fr)` }}
      >
        <NavLink to="/dashboard" end aria-label="Início">
          <span className="mobile-nav-icon">▦</span>
          <span>Dashboard</span>
        </NavLink>
        <NavLink to="/estoque" end aria-label="Estoque">
          <span className="mobile-nav-icon">◇</span>
          <span>Estoque</span>
        </NavLink>
        <NavLink to="/pedidos" end aria-label="Pedidos">
          <span className="mobile-nav-icon">🛒</span>
          <span>Pedidos</span>
        </NavLink>
        {podeVerRelatorios && (
          <NavLink to="/relatorios" end aria-label="Relatórios">
            <span className="mobile-nav-icon">▤</span>
            <span>Relatórios</span>
          </NavLink>
        )}
        <button
          type="button"
          className={`mobile-settings-trigger${configAberta ? " active" : ""}`}
          aria-label="Configurações"
          aria-expanded={configAberta}
          aria-controls="mobile-settings-drawer"
          onClick={() => setConfigAberta(true)}
        >
          <span className="mobile-nav-icon">⚙</span>
          <span>Configurações</span>
        </button>
      </nav>

      {configAberta && (
        <>
          <button
            type="button"
            className="mobile-settings-backdrop"
            aria-label="Fechar configurações"
            onClick={() => setConfigAberta(false)}
          />
          <aside
            id="mobile-settings-drawer"
            className="mobile-settings-drawer"
            role="dialog"
            aria-modal="true"
            aria-labelledby="mobile-settings-title"
          >
            <div className="mobile-settings-heading">
              <div>
                <span className="settings-eyebrow">KEYSTOCK</span>
                <h2 id="mobile-settings-title">Configurações</h2>
              </div>
              <button
                ref={botaoFecharRef}
                type="button"
                className="mobile-settings-close"
                aria-label="Fechar configurações"
                onClick={() => setConfigAberta(false)}
              >
                ×
              </button>
            </div>
            <nav className="mobile-settings-links" aria-label="Configurações da conta">
              {administrador && (
                <NavLink to="/usuarios" onClick={() => setConfigAberta(false)}>
                  <span className="settings-link-icon">♙</span>
                  <span>
                    <strong>Usuários e convites</strong>
                    <small>Gerencie acessos e convide pessoas</small>
                  </span>
                  <span className="settings-link-arrow">›</span>
                </NavLink>
              )}
              <NavLink to="/perfil" onClick={() => setConfigAberta(false)}>
                <span className="settings-link-icon">●</span>
                <span>
                  <strong>Perfil</strong>
                  <small>Consulte seus dados da conta</small>
                </span>
                <span className="settings-link-arrow">›</span>
              </NavLink>
            </nav>
          </aside>
        </>
      )}
    </>
  );
}
