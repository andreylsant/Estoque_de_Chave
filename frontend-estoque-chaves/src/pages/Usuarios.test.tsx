import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { Usuarios } from "./Usuarios";

const apiMock = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  patch: vi.fn(),
}));

vi.mock("../services/api", () => ({ api: apiMock }));

describe("Usuários e convites", () => {
  beforeEach(() => {
    cleanup();
    vi.clearAllMocks();
    apiMock.get.mockResolvedValue({ data: [] });
  });

  it("permite escolher papel e alternar o acesso a relatórios", () => {
    render(<Usuarios />);

    const funcionario = screen.getByRole("radio", { name: /Funcionário/ });
    const administrador = screen.getByRole("radio", { name: /Administrador/ });
    const relatorios = screen.getByRole("switch", { name: "Acesso a relatórios" });

    expect(funcionario).toBeChecked();
    expect(administrador).not.toBeChecked();
    expect(relatorios).not.toBeChecked();

    fireEvent.click(administrador);
    fireEvent.click(relatorios);

    expect(administrador).toBeChecked();
    expect(funcionario).not.toBeChecked();
    expect(relatorios).toBeChecked();
    expect(screen.getByText("ATIVADO")).toBeInTheDocument();
  });
});
