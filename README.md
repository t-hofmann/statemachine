# StateMachine

Project to implement a library to **visualize and execute** a state machine.

Its features are oriented on "[*UML state machine*](https://en.wikipedia.org/wiki/UML_state_machine)". 

We are not so bold as to promise that the execution semantics will comply to the "[*Precise Semantics of UML State Machines*](https://www.omg.org/spec/PSSM/)" but it provides orientation. 

Overall we aim for a reasonable and tested implementation.


## Planned Features

![preview](media/preview.png)

- **Machine** (recursive model)
  - **Submachines**
  - **States**
    - OnEntry actions
    - OnExit actions
  - **Transitions** (cross submachine borders)
    - Trigger
    - Guards
    - Effect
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
      - Fork/Join (parallel execution)
- **Export**
  - DOT 
  - SVG
- **Language Bindings**
  - python

## Sample Process

A process with four *states* (**initialized**, **started**, **stopped**, **done**).

The *triggers* **start**, **stop** and **quit** can be sent to that process. A *transition* from a *state* is taken once a matching *trigger* is received, else the *default transition* (if any) is used.

The **started** *state* loops through its *default transition* (dashed transition) until it receives a trigger telling it to either **stop** or **quit**. The *effect* of that *default transition* is **working** (prefixed with "/").

![process](src/v3.mockups/process/process.svg)

A corresponding [DOT-file](src/v3.mockups/process/process.dot) is also available.

## Book in a Library [DEU]

Following is a rough sketch of one book in a library.

The diamond signifies a *Choice* pseudo state. An inspection before it leads to a choice the *transitions* after the *choice* have corresponding *guards* (in square brackets).

![library](src/v3.mockups/library/library.svg)
