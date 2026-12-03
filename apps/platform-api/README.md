# platform-api

Shared backend for Playmoro. Not started.

Overlap and Letter Duel still each ship their own Go server. This service is where accounts, friends, scores, and shared game state will live. Games call it. A game gets a separate service only when it needs realtime play, heavy computation, or isolation.
