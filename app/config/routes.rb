Rails.application.routes.draw do
  root "dashboard#index"

  get "login", to: "sessions#new"
  post "login", to: "sessions#create"
  delete "logout", to: "sessions#destroy"

  resources :dashboard, only: [:index] do
    collection do
      post :upload
      get :visualization
    end
  end

  get "up" => "rails/health#show", as: :rails_health_check
end
