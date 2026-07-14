{ pkgs, lib, config, inputs, ... }:

{
    # https://devenv.sh/basics/
    env.GREET = "devenv";

    # https://devenv.sh/packages/
    packages = [
        pkgs.ollama
        pkgs.open-webui
    ];

    env.OLLAMA_BASE_URL = "http://127.0.0.1:11434";
    env.DATA_DIR = "./.devenv/state/open-webui";

    languages.javascript = {
        enable = true;
        npm = {
            enable = true;
            install.enable = true;
        };
    };

    processes.ollama.exec = "ollama serve";

    processes.open-webui.exec = ''
        mkdir -p $DATA_DIR
        open-webui serve --host 127.0.0.1 --port 8080
    '';

    processes.tailwind.exec = ''
        npx @tailwindcss/cli -i static/css/input.css -o static/css/output.css --watch
    '';

}
