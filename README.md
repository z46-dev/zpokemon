![Tests](https://img.shields.io/github/actions/workflow/status/z46-dev/zpokemon/ci.yml?branch=main&event=push&label=CI)
![Made with Golang](https://img.shields.io/badge/-Made_with_Golang-007d9c?logo=go&logoColor=white)

# zpokemon

A fan-made pokemon battle simulator in go

## Features

### Everything's a library

Each individual component of this (the dex, battle engine, ai, match server, multiplayer account server, etc.) is designed to be plug-and play in your own projects.

This makes it easy to integrate individual components into your own projects without having to use the entire simulator, for instance you could even make a bot that interfaces with a match server and uses data from the dex and the battle engine and feeds it to a LLM for decision making.

### Included libraries for training models

The project includes several libraries that facilitate the training of machine learning models for various aspects of the game, such as battle strategy, move prediction, and opponent modeling.

### Cross-platform GUI

Play battles in your browser or natively for Windows, Linux, Mac, and other platforms!

### Features equal to Pokémon Champions

The simulator aims to provide a feature set comparable to that of Pokémon Champions. If features in other Pokémon games are included here, they will use the rules defined by the respective games. If those features become available in Pokémon Champions, they will be updated to match that.

A good example of this would be Greninja's Battle Bond ability. In Ultra Sun and Ultra Moon, Greninja transforms into Ash-Greninja when it knocks out an opponent's Pokémon, gaining a significant boost in power. In Pokémon Champions, Battle Bond raises Greninja's Attack, Special Attack, and Speed stats are raised one stage. In this simulator, the Ash-Greninja Battle Bond ability would be included, however would not be available in regulations from Pokémon Champions, and would also be marked with "Alternative"

### Drawbacks

Initially, only Generation 1 Pokémon, moves, abilities, and items are supported, with the exception of Mega Evolutions, Dynamax/Gigantamax, Z-Moves, and other special mechanics introduced in later generations, to facilitate easy early development.

Additionally, the AI and battle strategies are still in early development, so the simulator may not always provide the most challenging or realistic battles.
