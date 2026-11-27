# Statemachine

Project to implement a statemachine as an **executor** with states (onEntry, onExit), transitions  (trigger, guards, effects), and submachines.

It's features are oriented on UML's statechart diagram. 
The execution semantics will be reasonable and tested.

## Planned Features:

- **Machine**
  - **Submachines**
  - **States**
    - OnEntry
    - OnExit
  - **Transitions**
    - Trigger
    - Guards
    - Effect
  - **Fork/Join**
  - **State Types**
    - State
    - End
    - Terminate
    - Initial
    - Entry
    - Exit
    - Pseudo States
      - Choice
      - Junction
- **Export**
  - DOT 
  - SVG
- **Language Bindings**
  - python

## Sample Process

A process with four *states* (**initialized**, **started**, **stopped**, **done**).

The *triggers* **start**, **stop** and **quit** can be sent to that process. A *transition* from a *state* is taken once a matching *trigger* is received, else the *default transition* (if any) is used.

The **started** *state* loops through its *default transition* (dashed transition) until it receives a trigger telling it to either **stop** or **quit**. That *default transition* has an *effect* (prefixed with "/")called working **working**.

![process](src/v3.mockups/process/process.svg)

## Book in a Library [DEU]

Following is a rough sketch of one book in a library.

The diamond signifies a *Choice* pseudo state. An inspection before it leads to a choice the *transitions* after the *choice* have corresponding *guards* (in square brackets).

![library](src/v3.mockups/library/library.svg)