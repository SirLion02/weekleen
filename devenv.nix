{ pkgs, lib, config, inputs, ... }:

{
    # https://devenv.sh/basics/
    env.GREET = "devenv";

    # https://devenv.sh/packages/
    packages = [
        pkgs.tailwindcss-language-server
        pkgs.vscode-langservers-extracted
    ];

    languages.javascript = {
        enable = true;
        npm = {
            enable = true;
            install.enable = true;
        };
    };
}
