#!/bin/bash

# 🎨 ada-love-core Runner Script
# Colorful menu with emoji for development tasks

# ──────────────────────────────────────────────────────────────
# Cores e Estilos
# ──────────────────────────────────────────────────────────────
readonly RED='\033[0;31m'
readonly GREEN='\033[0;32m'
readonly YELLOW='\033[0;33m'
readonly BLUE='\033[0;34m'
readonly MAGENTA='\033[0;35m'
readonly CYAN='\033[0;36m'
readonly WHITE='\033[0;37m'
readonly BOLD='\033[1m'
readonly UNDERLINE='\033[4m'
readonly NC='\033[0m' # No Color

# ──────────────────────────────────────────────────────────────
# Funções de UI
# ──────────────────────────────────────────────────────────────
print_header() {
    echo -e "${CYAN}"
    echo "╔══════════════════════════════════════════════════════════════╗"
    echo "║                   🚀 ada-love-core CLI                       ║"
    echo "╚══════════════════════════════════════════════════════════════╝"
    echo -e "${NC}"
}

print_menu() {
    echo -e "${BOLD}📋 Menu de Opções:${NC}"
    echo ""
    echo -e "  ${GREEN}①${NC} ${BOLD}▶️  Run${NC}           - Executar o servidor (porta 8080)"
    echo -e "  ${GREEN}②${NC} ${BOLD}🔨 Build${NC}          - Compilar o projeto"
    echo -e "  ${YELLOW}③${NC} ${BOLD}🧪 Testes Unitários${NC}  - Executar testes unitários"
    echo -e "  ${BLUE}④${NC} ${BOLD}🔌 Testes Integração${NC} - Testes de integração"
    echo -e "  ${MAGENTA}⑤${NC} ${BOLD}✨ Format${NC}         - Formatar código (gofmt)"
    echo -e "  ${RED}⑥${NC} ${BOLD}🔍 Vet${NC}            - Executar go vet"
    echo -e "  ${WHITE}⑦${NC} ${BOLD}🧹 Clean${NC}          - Limpar binários"
    echo -e "  ${RED}⁰${NC} ${BOLD}🚪 Sair${NC}           - Sair do menu"
    echo ""
}

print_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

print_error() {
    echo -e "${RED}❌ $1${NC}"
}

print_info() {
    echo -e "${BLUE}ℹ️  $1${NC}"
}

print_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

print_spinner() {
    local -a spin_chars=('⠋' '⠙' '⠹' '⠸' '⼸' '⠴' '⦾' '⣷')
    local i=0
    local msg="$1"
    echo -n -e "${CYAN}$msg ${spin_chars[$i]}...${NC}"
    while true; do
        printf "\r${CYAN}$msg ${spin_chars[$i]}...${NC}"
        i=$(( (i+1) % 8 ))
        sleep 0.1
    done
}

stop_spinner() {
    echo -e "\r${GREEN}✅ $1${NC}"
}

# ──────────────────────────────────────────────────────────────
# Funções de Tarefas
# ──────────────────────────────────────────────────────────────
run_server() {
    print_info "Iniciando servidor em http://localhost:8888..."
    echo ""
    go run .
}

build_project() {
    print_info "Compilando projeto..."
    local spinner_pid=$!
    (print_spinner "Compilando") &
    spinner_pid=$!

    if go build -o /tmp/ada-love-core . 2>/dev/null; then
        kill $spinner_pid 2>/dev/null || true
        print_success "Compilação concluída! 🎉"
        print_info "Binário em: ${GREEN}/tmp/ada-love-core${NC}"
    else
        kill $spinner_pid 2>/dev/null || true
        print_error "Falha na compilação!"
        return 1
    fi
}

run_unit_tests() {
    print_info "Executando testes unitários..."
    echo ""
    if go test -v -race ./... 2>&1 | grep -v "^(?!PASS|FAIL|===)" | head -50; then
        print_success "Testes unitários concluídos! ✅"
    else
        print_warning "Nenhum teste unitário encontrado ou falha detectada"
    fi
}

run_integration_tests() {
    print_info "Executando testes de integração..."
    echo ""

    # Verifica se o servidor está rodando
    if curl -s http://localhost:8888/api/workspaces > /dev/null 2>&1; then
        print_warning "Servidor já está rodando!"
        print_info "Testando endpoints..."
        
        # Teste GET /api/workspaces
        echo -e "\n${CYAN}🧪 Testando GET /api/workspaces${NC}"
        if curl -s http://localhost:8888/api/workspaces | jq . > /dev/null 2>&1; then
            print_success "GET /api/workspaces: OK"
        else
            print_error "GET /api/workspaces: FALHOU"
        fi

        # Teste POST /api/chat
        echo -e "\n${CYAN}🧪 Testando POST /api/chat${NC}"
        local response=$(curl -s -X POST http://localhost:8888/api/chat \
            -H "Content-Type: application/json" \
            -d '{"session_id":"test-session","message":"hello"}')
        if echo "$response" | jq -e '.response' > /dev/null 2>&1; then
            print_success "POST /api/chat: OK"
            print_info "Resposta: $(echo "$response" | jq -r '.response')"
        else
            print_error "POST /api/chat: FALHOU"
        fi
    else
        print_warning "Servidor não está rodando! Iniciando..."
        print_info "Execute: $0 (opção 1) para iniciar o servidor"
    fi
}

format_code() {
    print_info "Formatando código com gofmt..."
    if gofmt -s -w . 2>/dev/null; then
        print_success "Código formatado com sucesso! ✨"
    else
        print_error "Falha ao formatar código"
    fi
}

run_vet() {
    print_info "Executando go vet..."
    if go vet ./... 2>/dev/null; then
        print_success "Análise estática concluída! 🔍"
    else
        print_error "Problemas encontrados pelo vet!"
        go vet ./...
    fi
}

clean_binaries() {
    print_info "Limpando binários..."
    rm -f /tmp/ada-love-core
    print_success "Binários limpos! 🧹"
}

# ──────────────────────────────────────────────────────────────
# Main Loop
# ──────────────────────────────────────────────────────────────
main() {
    clear
    print_header
    print_menu

    while true; do
        echo -ne "${BOLD}👉 Escolha uma opção (1-7 ou 0 para sair): ${NC}"
        read -r choice

        case $choice in
            1)
                clear
                print_header
                run_server
                ;;
            2)
                clear
                print_header
                build_project
                echo ""
                read -p "Pressione Enter para continuar..."
                ;;
            3)
                clear
                print_header
                run_unit_tests
                echo ""
                read -p "Pressione Enter para continuar..."
                ;;
            4)
                clear
                print_header
                run_integration_tests
                echo ""
                read -p "Pressione Enter para continuar..."
                ;;
            5)
                clear
                print_header
                format_code
                echo ""
                read -p "Pressione Enter para continuar..."
                ;;
            6)
                clear
                print_header
                run_vet
                echo ""
                read -p "Pressione Enter para continuar..."
                ;;
            7)
                clear
                print_header
                clean_binaries
                echo ""
                read -p "Pressione Enter para continuar..."
                ;;
            0)
                clear
                echo -e "${GREEN}🎉 Obrigado por usar ada-love-core! Até a próxima! 🚀${NC}"
                exit 0
                ;;
            *)
                print_error "Opção inválida! 🤔"
                ;;
        esac

        clear
        print_header
        print_menu
    done
}

# Verifica se jq está instalado (para testes de integração)
if ! command -v jq &> /dev/null; then
    print_warning "jq não encontrado - testes de integração podem ter limitações"
fi

# Inicia o menu
main