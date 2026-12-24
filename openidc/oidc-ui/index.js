// Au démarrage de la page : init
function init() {

    // Connecté ou pas 
    
    fetch( "./auth/logged" )
    .then(response => response.json())
    .then(data => {     
          if ( data ) {
            const username = data

            // Selon connecté ou pas
            document.getElementById("username").textContent = username
            document.getElementById("logged").hidden = (!username)
            document.getElementById("notlogged").hidden = (username)
          }
    })
    .catch(error => {
       console.error("Request failed:", error);

    })    

    // global ou pas : ici, sans client, toujours global
    document.getElementById("global").value = "True"

    // Post logout : ici, sans client, reste ici
    document.getElementById("redirect").value = ""
}
