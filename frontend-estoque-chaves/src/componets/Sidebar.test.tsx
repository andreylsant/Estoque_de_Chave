import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { MemoryRouter } from "react-router-dom";
import { Sidebar } from "./Sidebar";

describe("Sidebar mobile settings", () => {
  beforeEach(() => {
    cleanup();
    localStorage.clear();
  });

  it("opens settings and shows user invitations only to administrators", () => {
    localStorage.setItem("usuario", JSON.stringify({ papel: "administrador" }));
    render(
      <MemoryRouter>
        <Sidebar />
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole("button", { name: "Configurações" }));

    const dialog = screen.getByRole("dialog", { name: "Configurações" });
    expect(within(dialog).getByRole("link", { name: /Usuários e convites/ })).toBeInTheDocument();

    fireEvent.click(within(dialog).getByRole("button", { name: "Fechar configurações" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("does not show user invitations to regular users", () => {
    localStorage.setItem("usuario", JSON.stringify({ papel: "funcionario" }));
    render(
      <MemoryRouter>
        <Sidebar />
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole("button", { name: "Configurações" }));

    const dialog = screen.getByRole("dialog", { name: "Configurações" });
    expect(within(dialog).queryByRole("link", { name: /Usuários e convites/ })).not.toBeInTheDocument();
    expect(within(dialog).getByRole("link", { name: /Perfil/ })).toBeInTheDocument();

    fireEvent.click(within(dialog).getByRole("button", { name: "Fechar configurações" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });
});
