import {
  BrowserRouter,
  Navigate,
  Route,
  Routes,
  Outlet,
} from "react-router-dom";
import { useEffect, useState } from "react";
import { api } from "../services/api";

import { Layout } from "../componets/layout";
import { Login } from "../pages/Login";
import { Convite } from "../pages/Convite";
import { Usuarios } from "../pages/Usuarios";
import { Perfil } from "../pages/Perfil";
import { RecuperarSenha } from "../pages/RecuperarSenha";
import { RedefinirSenha } from "../pages/RedefinirSenha";
import { Dashboard } from "../pages/Dashboard";
import { Estoque } from "../pages/Estoque";
import { NovoProduto } from "../pages/NovoProduto";
import { Pedidos } from "../pages/Pedido";
import { Relatorios } from "../pages/Relatorios";

function ProtectedRoute() {
  const token = localStorage.getItem("token");

  if (!token) {
    return <Navigate to="/login" replace />;
  }

  return <Outlet />;
}

function usuarioLocal(): { papel?: string; acessoRelatorios?: boolean } | null {
  try {
    return JSON.parse(localStorage.getItem("usuario") || "null") as { papel?: string; acessoRelatorios?: boolean } | null;
  } catch {
    return null;
  }
}

function AdminRoute() {
  const permitido = usuarioLocal()?.papel === "administrador";
  return permitido ? <Outlet /> : <Navigate to="/estoque" replace />;
}

function ReportRoute() {
  const usuario = usuarioLocal();
  const permitido = usuario?.papel === "administrador" || usuario?.acessoRelatorios === true;
  return permitido ? <Outlet /> : <Navigate to="/estoque" replace />;
}

export function AppRoutes() {
  const [, atualizarPermissoes] = useState(0);

  useEffect(() => {
    if (!localStorage.getItem("token")) {
      return;
    }

    api.get("/conta")
      .then((response) => {
        localStorage.setItem("usuario", JSON.stringify(response.data));
        atualizarPermissoes((versao) => versao + 1);
      })
      .catch(() => {
        // A sessão é validada pelos interceptadores da API.
      });
  }, []);

  return (
    <BrowserRouter>
      <Routes>
        <Route
          path="/login"
          element={<Login />}
        />

          <Route path="/convite/:token" element={<Convite />} />

          <Route
            path="/recuperar-senha"
            element={<RecuperarSenha />}
          />
          <Route
            path="/redefinir-senha"
            element={<RedefinirSenha />}
          />

        <Route element={<ProtectedRoute />}><Route element={<Layout />}>
          <Route
            path="/dashboard"
            element={<Dashboard />}
          />

          <Route
            path="/estoque"
            element={<Estoque />}
          />

          <Route element={<AdminRoute />}>
            <Route
              path="/produtos/novo"
              element={<NovoProduto />}
            />
            <Route
              path="/usuarios"
              element={<Usuarios />}
            />
          </Route>

          <Route
            path="/perfil"
            element={<Perfil />}
          />

          <Route
            path="/pedidos"
            element={<Pedidos />}
          />

          <Route element={<ReportRoute />}>
            <Route
              path="/relatorios"
              element={<Relatorios />}
            />
          </Route>
        </Route></Route>

        <Route
          path="*"
          element={
            <Navigate
              to="/dashboard"
              replace
            />
          }
        />
      </Routes>
    </BrowserRouter>
  );
}